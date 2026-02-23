package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"sort"
	"time"

	"interview/internal/models"
	"interview/internal/repository"
)

type RecommendationService interface {
	GetRecommendationsForUser(ctx context.Context, userID int) ([]models.Recommendation, error)
}

type recommendationService struct {
	repo repository.RecommendationRepository
}

func NewRecommendationService(repo repository.RecommendationRepository) RecommendationService {
	// Initialize deterministic randomness for failures/latency
	rand.Seed(time.Now().UnixNano())
	return &recommendationService{repo: repo}
}

func (s *recommendationService) GetRecommendationsForUser(ctx context.Context, userID int) ([]models.Recommendation, error) {
	// 1. Check Redis Cache
	cachedResult, err := s.repo.GetCachedRecommendation(ctx, userID)
	if err != nil {
		log.Printf("Redis error for user %d: %v", userID, err)
	} else if cachedResult != nil {
		var recs []models.Recommendation
		if err := json.Unmarshal(cachedResult, &recs); err == nil {
			return recs, nil
		}
	}

	// 2. Simulate AI Model Latency and Failure
	if err := s.simulateModelCall(); err != nil {
		return nil, err
	}

	// 3. Get Watch History
	watchedIDs, err := s.repo.GetUserWatchHistory(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get watch history: %v", err)
	}

	// 4. Get Favorite Genres (weights)
	genreWeights, err := s.repo.GetUserFavoriteGenres(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get favorite genres: %v", err)
	}

	// 5. Get Candidates
	candidates, err := s.repo.GetCandidates(ctx, watchedIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to get candidates: %v", err)
	}

	// 6. Score Candidates
	var recommendations []models.Recommendation
	now := time.Now()

	for _, c := range candidates {
		// Popularity Score (40%)
		// Assuming PopularityScore is 0-100
		popScore := (c.PopularityScore / 100.0) * 0.4

		// Genre Score (35%)
		genreScore := 0.0
		if weight, exists := genreWeights[c.Genre]; exists {
			genreScore = weight * 0.35
		} else {
			// fallback generic score if no history
			genreScore = 0.1 * 0.35
		}

		// Recency Score (15%)
		// Newer content gets higher score
		t, _ := time.Parse(time.RFC3339, c.CreatedAt)
		ageHours := now.Sub(t).Hours()
		recencyFactor := 1.0 - (ageHours / (30 * 24)) // 30 days scale
		if recencyFactor < 0 {
			recencyFactor = 0.0
		}
		recScore := recencyFactor * 0.15

		// Exploration Score (10%)
		// random factor between -0.05 and 0.05
		randomFactor := (rand.Float64() * 0.1) - 0.05
		noiseScore := randomFactor * 0.1

		totalScore := popScore + genreScore + recScore + noiseScore

		recommendations = append(recommendations, models.Recommendation{
			ContentID: c.ID,
			Title:     c.Title,
			Genre:     c.Genre,
			Score:     totalScore,
		})
	}

	// 7. Sort and take top 10
	sort.Slice(recommendations, func(i, j int) bool {
		return recommendations[i].Score > recommendations[j].Score
	})

	if len(recommendations) > 10 {
		recommendations = recommendations[:10]
	}

	// 8. Cache the Result (TTL 5-15 mins)
	forCaching, _ := json.Marshal(recommendations)
	ttl := rand.Intn(10) + 5 // 5 to 15 minutes
	_ = s.repo.SetCachedRecommendation(ctx, userID, forCaching, ttl*60)

	return recommendations, nil
}

// simulateModelCall simulates latency between 50-150ms and a 5-10% failure rate
func (s *recommendationService) simulateModelCall() error {
	// Latency 50 - 150 ms
	latency := time.Duration(rand.Intn(101)+50) * time.Millisecond
	time.Sleep(latency)

	// Failure 5-10% (let's say 8%)
	failureRoll := rand.Intn(100)
	if failureRoll < 8 {
		return errors.New("model service temporarily unavailable")
	}

	return nil
}
