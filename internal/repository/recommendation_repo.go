package repository

import (
	"context"
	"time"

	"fmt"

	"github.com/redis/go-redis/v9"
)

type recommendationRepo struct {
	db *DB
}

func NewRecommendationRepository(db *DB) RecommendationRepository {
	return &recommendationRepo{db: db}
}

func (r *recommendationRepo) GetUserWatchHistory(ctx context.Context, userID int) ([]int, error) {
	query := `SELECT content_id FROM user_watch_history WHERE user_id = $1`
	rows, err := r.db.Postgres.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func (r *recommendationRepo) GetCandidates(ctx context.Context, excludeContentIDs []int) ([]CandidateContent, error) {
	query := `SELECT id, title, genre, popularity_score, created_at FROM contents`
	var args []any
	if len(excludeContentIDs) > 0 {
		query += " WHERE id != ALL($1)"
		args = append(args, excludeContentIDs)
	}

	rows, err := r.db.Postgres.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var candidates []CandidateContent
	for rows.Next() {
		var c CandidateContent
		var createdAt time.Time
		if err := rows.Scan(&c.ID, &c.Title, &c.Genre, &c.PopularityScore, &createdAt); err != nil {
			return nil, err
		}
		c.CreatedAt = createdAt.Format(time.RFC3339)
		candidates = append(candidates, c)
	}
	return candidates, nil
}

func (r *recommendationRepo) GetUserFavoriteGenres(ctx context.Context, userID int) (map[string]float64, error) {
	// Simple assumption: calculate weight based on watched history count per genre
	query := `
		SELECT c.genre, COUNT(*) as cnt
		FROM user_watch_history uwh
		JOIN contents c ON uwh.content_id = c.id
		WHERE uwh.user_id = $1
		GROUP BY c.genre
	`
	rows, err := r.db.Postgres.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	genreCounts := make(map[string]float64)
	total := 0.0
	for rows.Next() {
		var genre string
		var cnt float64
		if err := rows.Scan(&genre, &cnt); err != nil {
			return nil, err
		}
		genreCounts[genre] = cnt
		total += cnt
	}

	// Normalize
	if total > 0 {
		for g, cnt := range genreCounts {
			genreCounts[g] = cnt / total
		}
	}

	return genreCounts, nil
}

func (r *recommendationRepo) GetCachedRecommendation(ctx context.Context, userID int) ([]byte, error) {
	key := fmt.Sprintf("recommendation:user:%d", userID)
	val, err := r.db.Redis.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, nil // Cache miss
	}
	return val, err
}

func (r *recommendationRepo) SetCachedRecommendation(ctx context.Context, userID int, data []byte, ttlSeconds int) error {
	key := fmt.Sprintf("recommendation:user:%d", userID)
	return r.db.Redis.Set(ctx, key, data, time.Duration(ttlSeconds)*time.Second).Err()
}
