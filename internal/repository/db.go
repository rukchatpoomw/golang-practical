package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type DB struct {
	Postgres *pgxpool.Pool
	Redis    *redis.Client
}

func NewDB(postgres *pgxpool.Pool, redisClient *redis.Client) *DB {
	return &DB{
		Postgres: postgres,
		Redis:    redisClient,
	}
}

// Interfaces
type RecommendationRepository interface {
	GetUserWatchHistory(ctx context.Context, userID int) ([]int, error)
	GetCandidates(ctx context.Context, excludeContentIDs []int) ([]CandidateContent, error)
	GetUserFavoriteGenres(ctx context.Context, userID int) (map[string]float64, error)
	GetCachedRecommendation(ctx context.Context, userID int) ([]byte, error)
	SetCachedRecommendation(ctx context.Context, userID int, data []byte, ttlSeconds int) error
}

type CandidateContent struct {
	ID              int
	Title           string
	Genre           string
	PopularityScore float64
	CreatedAt       string
}
