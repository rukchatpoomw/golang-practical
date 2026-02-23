package worker

import (
	"context"
	"interview/internal/models"
	"interview/internal/service"
	"sync"
)

type Result struct {
	UserID          int                     `json:"user_id"`
	Recommendations []models.Recommendation `json:"recommendations"`
	Error           error                   `json:"-"`
	ErrorMsg        string                  `json:"error,omitempty"`
}

type RecommendationWorkerPool struct {
	service    service.RecommendationService
	numWorkers int
}

func NewRecommendationWorkerPool(svc service.RecommendationService, workers int) *RecommendationWorkerPool {
	return &RecommendationWorkerPool{
		service:    svc,
		numWorkers: workers,
	}
}

func (wp *RecommendationWorkerPool) ProcessBatch(ctx context.Context, userIDs []int) []Result {
	jobs := make(chan int, len(userIDs))
	results := make(chan Result, len(userIDs))

	var wg sync.WaitGroup

	// Start workers
	for i := 0; i < wp.numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for userID := range jobs {
				recs, err := wp.service.GetRecommendationsForUser(ctx, userID)
				res := Result{
					UserID: userID,
				}
				if err != nil {
					res.Error = err
					res.ErrorMsg = err.Error()
				} else {
					res.Recommendations = recs
				}
				results <- res
			}
		}()
	}

	// Send jobs
	for _, id := range userIDs {
		jobs <- id
	}
	close(jobs)

	// Wait for workers to finish
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	var finalResults []Result
	for res := range results {
		finalResults = append(finalResults, res)
	}

	return finalResults
}
