# Coding Exercise

Write an initial implementation for a simple Golang application that polls an external service for 
jobs, executes a script against a target system for each job, & returns the script execution 
response to the external service.

The `jobs`, `target`, & `faker` packages are provided & should not be changed. These packages 
simulate the external jobs service & the target system the scripts are executed against.

These are the three functions that you will need to use:

- `jobs.GetJobs`
- `jobs.PostResult`
- `target.Execute`

## Goals

- scale to handle 10 jobs concurrently
- provide structured logging
- support mocking external systems for unit tests
- implement a 5 second timeout for scripts executed against a target system

We have provided a starting point which you can run: `(cd ./go && go run ./cmd/job-runner/main.go)`.

You shouldn't spend longer than 2 hours on this exercise. You don't need to implement all of the goals, just make sure that you have considered them, & be prepared to discuss your solution later.

Please don't share this exercise or solution on any public profiles. Thanks!
