package app

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"
)

type JobService interface {
	GetJobs(ctx context.Context) ([]Job, error)
	PostResult(ctx context.Context, jobID string, result Result) error
}

type TargetExecutor interface {
	Execute(ctx context.Context, name string, input []byte) ([]byte, error)
}

type Job struct {
	ID     string            `json:"id"`
	Script string            `json:"script"`
	Input  map[string]string `json:"input"`
}

type Result struct {
	Success bool              `json:"success"`
	Error   string            `json:"error"`
	Output  map[string]string `json:"output"`
}

type jobrunner struct {
	scriptTimeout   time.Duration
	logger          *slog.Logger
	jobService      JobService
	targetExecutor  TargetExecutor
	jobPollInterval time.Duration
}

func NewApp(scriptTimeout time.Duration) *jobrunner {
	return &jobrunner{
		scriptTimeout:   scriptTimeout,
		logger:          slog.With("component", "job-runner"),
		jobService:      defaultJobsClient{},
		targetExecutor:  defaultTargetClient{},
		jobPollInterval: 1 * time.Second,
	}
}

func NewAppWithDeps(scriptTimeout time.Duration, js JobService, tgt TargetExecutor, jobPollInterval time.Duration, logger *slog.Logger) *jobrunner {
	if logger == nil {
		logger = slog.With("component", "job-runner")
	}
	return &jobrunner{
		scriptTimeout:  scriptTimeout,
		logger:         logger,
		jobService:     js,
		targetExecutor: tgt,

		jobPollInterval: jobPollInterval,
	}
}

func (a *jobrunner) Run(ctx context.Context, maxJobs int) error {
	a.logger.Info("Starting job runner", "max_concurrent_jobs", maxJobs, "timeout", a.scriptTimeout)

	sem := make(chan struct{}, maxJobs)
	ticker := time.NewTicker(a.jobPollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			a.logger.Warn("Context cancelled", "error", ctx.Err())
			return ctx.Err()

		case <-ticker.C:
			jobsList, err := a.jobService.GetJobs(ctx)
			if err != nil {
				a.logger.Error("Failed to get jobs", "error", err)
				continue
			}
			if len(jobsList) == 0 {
				a.logger.Debug("No jobs available")
				continue
			}

			a.logger.Info("Fetched jobs", "count", len(jobsList))

			//var wg sync.WaitGroup
			for _, j := range jobsList {
				//wg.Add(1)
				sem <- struct{}{} // block when at channel "size" limit, until a "space" opens up
				go func(job Job) {
					//defer wg.Done()
					defer func() { <-sem }()
					a.runJob(ctx, job)
				}(j)
			}
			//wg.Wait()
		}
	}
}

func (a *jobrunner) runJob(ctx context.Context, job Job) {
	log := a.logger.With("job_id", job.ID, "script", job.Script)
	log.Info("Job started")

	jobCtx, cancel := context.WithTimeout(ctx, a.scriptTimeout)
	defer cancel()

	input, _ := json.Marshal(job.Input)
	out, err := a.targetExecutor.Execute(jobCtx, job.Script, input)

	res := Result{}
	if err != nil {
		res.Success = false
		res.Error = err.Error()
		log.Error("Execution failed", "error", err)
	} else {
		res.Success = true
		_ = json.Unmarshal(out, &res.Output)
		log.Info("Execution succeeded")
	}

	if err := a.jobService.PostResult(ctx, job.ID, res); err != nil {
		log.Error("PostResult failed", "error", err)
		return
	}
	log.Info("Job complete", "success", res.Success)
}
