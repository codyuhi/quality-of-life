package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

func main() {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Read database config
	dbPath := getEnv("DB_PATH", "/app/data/quality-of-life.db")

	// Initialize database
	if err := InitDB(dbPath); err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}
	defer DB.Close()

	// Repair any previously seeded cities stuck with generic (37.0, -122.0) fallback coordinates
	if err := FixFallbackCoordinates(); err != nil {
		log.Printf("Coordinate repair warning: %v", err)
	}

	// Seed database if empty in the background
	go func() {
		if err := SeedDatabase(); err != nil {
			log.Printf("Seeder warnings or errors: %v", err)
		}
	}()

	// Initialize S3/MinIO
	s3Endpoint := getEnv("S3_ENDPOINT", "")
	s3AccessKey := getEnv("S3_ACCESS_KEY", "")
	s3SecretKey := getEnv("S3_SECRET_KEY", "")
	s3Bucket := getEnv("S3_BUCKET", "quality-of-life")
	s3SSL := getEnv("S3_USE_SSL", "false") == "true"

	if err := InitS3(s3Endpoint, s3AccessKey, s3SecretKey, s3Bucket, s3SSL); err != nil {
		log.Printf("MinIO S3 initialization warning: %v", err)
	}

	// Verify MinIO image cache status in background
	go VerifyCachedImages()

	// Bind handlers
	http.HandleFunc("/healthz", withCORS(HealthzHandler))

	citiesHandler := withCORS(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimSuffix(r.URL.Path, "/")
		if path == "/api/cities/count" || r.URL.Query().Get("count") != "" {
			CityCountHandler(w, r)
		} else if path == "/api/cities/scores" {
			CityScoresListHandler(w, r)
		} else if path == "/api/cities/match" {
			MatchCitiesHandler(w, r)
		} else if r.URL.Query().Get("search") != "" {
			SearchCitiesHandler(w, r)
		} else if path == "/api/cities" {
			ListCitiesHandler(w, r)
		} else {
			CityDetailsHandler(w, r)
		}
	})

	http.HandleFunc("/api/cities", citiesHandler)
	http.HandleFunc("/api/cities/", citiesHandler)

	http.HandleFunc("/api/urban_areas/", withCORS(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if strings.Contains(path, "/scores") {
			UrbanAreaScoresHandler(w, r)
		} else if strings.Contains(path, "/details") {
			UrbanAreaDetailsHandler(w, r)
		} else if strings.Contains(path, "/image-file") {
			UrbanAreaImageFileHandler(w, r)
		} else if strings.Contains(path, "/images") {
			UrbanAreaImagesHandler(w, r)
		} else {
			writeError(w, http.StatusNotFound, "Endpoint not found")
		}
	}))

	// Start server
	port := getEnv("PORT", "5001")
	log.Printf("Starting backend server on port %s...", port)
	if err := http.ListenAndServe(fmt.Sprintf(":%s", port), nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func getEnv(key, defaultVal string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return defaultVal
}
