package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"

	"interview/internal/handler"
	"interview/internal/repository"
	"interview/internal/service"
	"interview/internal/worker"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using env vars")
	}

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:password@localhost:5432/recommendation?sslmode=disable"
	}

	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "localhost:6379"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	ctx := context.Background()

	// Init Postgres
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to postgres: %v", err)
	}
	defer pool.Close()

	// Init Redis
	rdb := redis.NewClient(&redis.Options{
		Addr: redisURL,
	})
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("Failed to connect to redis: %v", err)
	}
	defer rdb.Close()

	// Init layers
	dbRepo := repository.NewDB(pool, rdb)
	recRepo := repository.NewRecommendationRepository(dbRepo)
	recService := service.NewRecommendationService(recRepo)

	// Init worker pool (e.g. 5 concurrent workers)
	workersStr := os.Getenv("WORKER_POOL_SIZE")
	workers, _ := strconv.Atoi(workersStr)
	if workers <= 0 {
		workers = 10
	}
	wp := worker.NewRecommendationWorkerPool(recService, workers)

	// Init HTTP Handler
	recHandler := handler.NewRecommendationHandler(recService, wp)

	// Routes
	http.HandleFunc("/recommendations/batch", recHandler.BatchRecommendation)
	http.HandleFunc("/recommendations/", recHandler.GetRecommendation)

	log.Printf("Starting server on port %s...", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
