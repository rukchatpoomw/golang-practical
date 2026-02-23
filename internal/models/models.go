package models

import "time"

type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type Content struct {
	ID              int       `json:"id"`
	Title           string    `json:"title"`
	Genre           string    `json:"genre"`
	PopularityScore float64   `json:"popularity_score"`
	CreatedAt       time.Time `json:"created_at"`
}

type UserWatchHistory struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	ContentID int       `json:"content_id"`
	WatchedAt time.Time `json:"watched_at"`
}

type RecommendationRequest struct {
	UserID int `json:"user_id"`
}

type BatchRecommendationRequest struct {
	UserIDs []int `json:"user_ids"`
}

type Recommendation struct {
	ContentID int     `json:"content_id"`
	Title     string  `json:"title"`
	Genre     string  `json:"genre"`
	Score     float64 `json:"score"`
}

type RecommendationResponse struct {
	UserID          int              `json:"user_id"`
	Recommendations []Recommendation `json:"recommendations"`
}
