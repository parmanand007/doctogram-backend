package main

import (
	"context"
	"net/http"
	"os"
	"time"

	"doctogram-backend/handlers"
	"doctogram-backend/logger"
	"doctogram-backend/middleware"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	minio "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func main() {
	lg := logger.New()
	lg.Info("starting doctogram backend")

	// Redis connection
	rdb := redis.NewClient(&redis.Options{
		Addr: os.Getenv("REDIS_ADDR"),
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		lg.Fatal("redis ping failed: " + err.Error())
	}

	// MinIO connection
	minioClient, err := minio.New(os.Getenv("MINIO_ENDPOINT"), &minio.Options{
		Creds:  credentials.NewStaticV4(os.Getenv("MINIO_ACCESS_KEY"), os.Getenv("MINIO_SECRET_KEY"), ""),
		Secure: os.Getenv("MINIO_USE_SSL") == "true",
	})
	if err != nil {
		lg.Fatal("minio init failed: " + err.Error())
	}
	_ = minioClient

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.RequestLogger(lg))

	api := r.Group("/api")
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})
		api.POST("/auth/login", handlers.LoginHandler)
		api.POST("/auth/register", handlers.RegisterHandler)
		api.GET("/feed", handlers.FeedHandler)
		api.POST("/posts", handlers.CreatePostHandler)
	}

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
