package app

import (
	"context"

	realjobs "github.com/sp/job-runner/go/internal/jobs"
	realtgt "github.com/sp/job-runner/go/internal/target"
)

// Thin adapters. Keep code isolated from external packages.
type defaultJobsClient struct{}

func (defaultJobsClient) GetJobs(ctx context.Context) ([]Job, error) {
	js, err := realjobs.GetJobs(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Job, len(js))
	for i, j := range js {
		out[i] = Job{ID: j.ID, Script: j.Script, Input: j.Input}
	}
	return out, nil
}

func (defaultJobsClient) PostResult(ctx context.Context, jobID string, r Result) error {
	return realjobs.PostResult(ctx, jobID, realjobs.Result{
		Success: r.Success,
		Error:   r.Error,
		Output:  r.Output,
	})
}

type defaultTargetClient struct{}

func (defaultTargetClient) Execute(ctx context.Context, name string, input []byte) ([]byte, error) {
	return realtgt.Execute(ctx, name, input)
}
