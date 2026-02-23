package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:password@localhost:5432/recommendation?sslmode=disable"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer pool.Close()

	fmt.Println("Connected to database. Starting seeding...")

	// Deterministic random seed
	rand.Seed(42)

	err = seedUsers(ctx, pool, 30)
	if err != nil {
		log.Fatalf("Failed to seed users: %v", err)
	}

	err = seedContents(ctx, pool, 100)
	if err != nil {
		log.Fatalf("Failed to seed contents: %v", err)
	}

	err = seedWatchHistory(ctx, pool, 300, 30, 100)
	if err != nil {
		log.Fatalf("Failed to seed watch history: %v", err)
	}

	fmt.Println("Seeding completed successfully.")
}

func seedUsers(ctx context.Context, pool *pgxpool.Pool, count int) error {
	fmt.Printf("Seeding %d users...\n", count)

	// Clear existing
	_, err := pool.Exec(ctx, "TRUNCATE TABLE user_watch_history, users RESTART IDENTITY CASCADE;")
	if err != nil {
		return fmt.Errorf("truncate error: %w", err)
	}

	var values []string
	var args []any

	for i := 1; i <= count; i++ {
		values = append(values, fmt.Sprintf("($%d)", i))
		args = append(args, fmt.Sprintf("User %d", i))
	}

	query := fmt.Sprintf("INSERT INTO users (name) VALUES %s", strings.Join(values, ", "))
	_, err = pool.Exec(ctx, query, args...)
	return err
}

func seedContents(ctx context.Context, pool *pgxpool.Pool, count int) error {
	fmt.Printf("Seeding %d contents...\n", count)

	// Clear existing
	_, err := pool.Exec(ctx, "TRUNCATE TABLE contents RESTART IDENTITY CASCADE;")
	if err != nil {
		return fmt.Errorf("truncate error: %w", err)
	}

	genres := []string{"Action", "Comedy", "Drama", "Sci-Fi", "Horror", "Romance", "Documentary"}

	for i := 1; i <= count; i++ {
		title := fmt.Sprintf("Movie %d", i)
		genre := genres[rand.Intn(len(genres))]
		popularity := rand.Float64() * 100.0 // 0 to 100

		// To keep batch insert simpler, inserting one by one or small batches. One by one is fine for 100.
		_, err := pool.Exec(ctx, "INSERT INTO contents (title, genre, popularity_score) VALUES ($1, $2, $3)", title, genre, popularity)
		if err != nil {
			return err
		}
	}
	return nil
}

func seedWatchHistory(ctx context.Context, pool *pgxpool.Pool, count int, userCount int, contentCount int) error {
	fmt.Printf("Seeding %d watch history records...\n", count)

	now := time.Now()

	for i := 0; i < count; i++ {
		userID := rand.Intn(userCount) + 1
		contentID := rand.Intn(contentCount) + 1

		// Random time in the past 30 days
		daysAgo := rand.Intn(30)
		hoursAgo := rand.Intn(24)
		watchedAt := now.Add(-time.Duration(daysAgo) * 24 * time.Hour).Add(-time.Duration(hoursAgo) * time.Hour)

		_, err := pool.Exec(ctx, "INSERT INTO user_watch_history (user_id, content_id, watched_at) VALUES ($1, $2, $3)", userID, contentID, watchedAt)
		if err != nil {
			return err
		}
	}
	return nil
}
