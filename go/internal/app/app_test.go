package app

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"
)

type fakeJobs struct {
	mu     sync.Mutex
	queue  [][]Job
	posted map[string]Result
	getErr error
}

func (f *fakeJobs) GetJobs(ctx context.Context) ([]Job, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.queue) == 0 {
		return nil, nil
	}
	out := f.queue[0]
	f.queue = f.queue[1:]
	return out, nil
}

func (f *fakeJobs) PostResult(ctx context.Context, id string, r Result) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.posted == nil {
		f.posted = make(map[string]Result)
	}
	f.posted[id] = r
	return nil
}

type fakeTarget struct {
	delay time.Duration
	fail  map[string]bool
}

func (t *fakeTarget) Execute(ctx context.Context, name string, input []byte) ([]byte, error) {
	if t.delay > 0 {
		select {
		case <-time.After(t.delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if t.fail != nil && t.fail[name] {
		return nil, io.EOF
	}
	out := map[string]string{"status": "ok", "echo": name}
	return json.Marshal(out)
}

func TestJobRunner_TableDriven(t *testing.T) {
	tests := []struct {
		name        string
		jobs        [][]Job
		failScripts map[string]bool
		delay       time.Duration
		timeout     time.Duration
		getErr      error
		expectPosts int
		wantFailIDs map[string]bool
	}{
		{
			name: "All succeed",
			jobs: [][]Job{
				{{ID: "1", Script: "a"}, {ID: "2", Script: "b"}},
				{},
			},
			timeout:     500 * time.Millisecond,
			expectPosts: 2,
		},
		{
			name: "One fails via EOF",
			jobs: [][]Job{
				{{ID: "1", Script: "ok"}, {ID: "2", Script: "bad"}},
				{},
			},
			failScripts: map[string]bool{"bad": true},
			timeout:     500 * time.Millisecond,
			expectPosts: 2,
			wantFailIDs: map[string]bool{"2": true},
		},
		{
			name: "Timeout",
			jobs: [][]Job{
				{{ID: "t1", Script: "slow"}},
				{},
			},
			delay:       300 * time.Millisecond,
			timeout:     100 * time.Millisecond,
			expectPosts: 1,
			wantFailIDs: map[string]bool{"t1": true},
		},
		{
			name:        "GetJobs repeatedly errors",
			getErr:      errors.New("network"),
			timeout:     200 * time.Millisecond,
			expectPosts: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			js := &fakeJobs{queue: tt.jobs, getErr: tt.getErr}
			tgt := &fakeTarget{fail: tt.failScripts, delay: tt.delay}
			logger := slog.New(slog.NewTextHandler(io.Discard, nil))

			app := NewAppWithDeps(tt.timeout, js, tgt, 100*time.Millisecond, logger)
			ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
			defer cancel()

			_ = app.Run(ctx, 5)

			js.mu.Lock()
			defer js.mu.Unlock()

			if len(js.posted) != tt.expectPosts {
				t.Fatalf("expected %d results, got %d", tt.expectPosts, len(js.posted))
			}

			for id, r := range js.posted {
				if tt.wantFailIDs[id] && r.Success {
					t.Errorf("expected job %s to fail", id)
				}
			}
		})
	}
}
