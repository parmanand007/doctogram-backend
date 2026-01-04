package main

import (
	"context"
	"net/http"
	"os"
	"time"

	"doctogram-backend/logger"
	"doctogram-backend/middleware"
	"doctogram-backend/router"

	"doctogram-backend/ent"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"

	minio "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	_ "github.com/lib/pq" 
)

func main() {
	lg := logger.New()
	lg.Info("starting doctogram backend")

	// ---------------------------------------
	// Redis Connection
	// ---------------------------------------
	rdb := redis.NewClient(&redis.Options{
		Addr: os.Getenv("REDIS_ADDR"),
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		lg.Fatal("redis ping failed: " + err.Error())
	}

	// ---------------------------------------
	// MinIO Connection
	// ---------------------------------------
	minioClient, err := minio.New(os.Getenv("MINIO_ENDPOINT"), &minio.Options{
		Creds:  credentials.NewStaticV4(os.Getenv("MINIO_ACCESS_KEY"), os.Getenv("MINIO_SECRET_KEY"), ""),
		Secure: os.Getenv("MINIO_USE_SSL") == "true",
	})
	if err != nil {
		lg.Fatal("minio init failed: " + err.Error())
	}
	_ = minioClient

	// ---------------------------------------
	// ENT Database Connection
	// ---------------------------------------
	client, err := ent.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		lg.Fatal("db connection failed: " + err.Error())
	}
	defer client.Close()

	// Auto-migration
	if err := client.Schema.Create(context.Background()); err != nil {
		lg.Fatal("schema migration failed: " + err.Error())
	}

	// ---------------------------------------
	// Setup Router (from router package)
	// ---------------------------------------
	r := router.SetupRouter(client)

	// Global Middleware
	r.Use(gin.Recovery())
	r.Use(middleware.RequestLogger(lg))

	// ---------------------------------------
	// Start Server
	// ---------------------------------------
	srv := &http.Server{
		Addr:         ":8000",
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		lg.Fatal("server failed: " + err.Error())
	}
}
