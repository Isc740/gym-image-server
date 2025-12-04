package main

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/Isc740/gym-image-server/internal/config"
	"github.com/Isc740/gym-image-server/internal/handlers"
	"github.com/Isc740/gym-image-server/internal/repository"
	"github.com/Isc740/gym-image-server/internal/routes"
)

func main() {
	cfg := config.New()
	logger, _ := zap.NewProduction()
	defer logger.Sync()
	sugar := logger.Sugar()

	sugar.Infof("starting image-server on %s", cfg.ServerAddr)

	repo, err := repository.NewMongoRepository(cfg, sugar.Desugar())
	if err != nil {
		sugar.Fatalf("failed to create repository: %v", err)
	}

	if err := repo.EnsureIndexes(context.Background()); err != nil {
		sugar.Warnf("couldn't ensure indexes: %v", err)
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.LoggerWithWriter(gin.DefaultWriter))

	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	h := handlers.NewImageHandler(repo, sugar, cfg)
	api := r.Group("/api")
	routes.RegisterImageRoutes(api, h)

	srv := &http.Server{
		Addr:    cfg.ServerAddr,
		Handler: r,
	}

	sugar.Infof("listening on %s", cfg.ServerAddr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		sugar.Fatalf("server error: %v", err)
	}
}
