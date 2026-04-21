package workerpool

import (
	"context"
	"fmt"
	"sync"
)

type Job struct {
	ID int
}

type Result struct {
	JobID    int
	WorkerID int
	Err      error
}

type Processor func(context.Context, Job) error

func Run(ctx context.Context, workers int, jobs []Job, processor Processor) ([]Result, error) {
	if workers < 1 {
		return nil, fmt.Errorf("workers must be at least 1")
	}
	if processor == nil {
		return nil, fmt.Errorf("processor is required")
	}

	jobCh := make(chan Job)
	resultCh := make(chan Result, len(jobs))

	var wg sync.WaitGroup
	for workerID := 1; workerID <= workers; workerID++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-jobCh:
					if !ok {
						return
					}
					resultCh <- Result{
						JobID:    job.ID,
						WorkerID: id,
						Err:      processor(ctx, job),
					}
				}
			}
		}(workerID)
	}

	go func() {
		defer close(jobCh)
		for _, job := range jobs {
			select {
			case <-ctx.Done():
				return
			case jobCh <- job:
			}
		}
	}()

	go func() {
		wg.Wait()
		close(resultCh)
	}()

	results := make([]Result, 0, len(jobs))
	for result := range resultCh {
		results = append(results, result)
	}

	if err := ctx.Err(); err != nil {
		return results, err
	}

	return results, nil
}
