package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"guvi-vote-polling/backend/internal/auth"
	"guvi-vote-polling/backend/internal/config"
	"guvi-vote-polling/backend/internal/db"
	"guvi-vote-polling/backend/internal/middleware"
	"guvi-vote-polling/backend/internal/polls"
	rdbpkg "guvi-vote-polling/backend/internal/redis"
	"guvi-vote-polling/backend/internal/realtime"
	"guvi-vote-polling/backend/internal/votes"
)

func main() {
	cfg := config.Load()

	// Safe startup diagnostic: which optional config came from the environment
	// vs. fell back to its default. Never logs actual values (secrets included).
	log.Printf(
		"config: MONGO_URI from env=%t REDIS_URL from env=%t JWT_SECRET from env=%t FRONTEND_ORIGIN from env=%t",
		os.Getenv("MONGO_URI") != "",
		os.Getenv("REDIS_URL") != "",
		os.Getenv("JWT_SECRET") != "",
		os.Getenv("FRONTEND_ORIGIN") != "",
	)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	mongoClient, database, err := db.Connect(ctx, cfg.MongoURI, cfg.MongoDBName)
	cancel()
	if err != nil {
		log.Fatalf("FATAL: mongo connect failed, exiting: %v", err)
	}

	if err := db.EnsureIndexes(context.Background(), database); err != nil {
		log.Fatalf("FATAL: mongo index setup failed, exiting: %v", err)
	}

	rdbCtx, rdbCancel := context.WithTimeout(context.Background(), 15*time.Second)
	rdb, err := rdbpkg.Connect(rdbCtx, cfg.RedisURL)
	rdbCancel()
	if err != nil {
		log.Fatalf("FATAL: redis connect failed, exiting: %v", err)
	}

	usersCol := database.Collection("users")
	pollsCol := database.Collection("polls")
	votesCol := database.Collection("votes")

	authHandler := auth.NewHandler(usersCol, cfg.JWTSecret)
	pollsHandler := polls.NewHandler(pollsCol, votesCol, rdb)
	votesService := votes.NewService(pollsCol, votesCol, rdb)
	hub := realtime.NewHub(rdb)

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery(), middleware.CORS(cfg.FrontendOrigin))

	api := router.Group("/api")

	authGroup := api.Group("/auth")
	authGroup.POST("/signup", middleware.RateLimit(rdb, "signup", 10, time.Minute), authHandler.Signup)
	authGroup.POST("/login", middleware.RateLimit(rdb, "login", 10, time.Minute), authHandler.Login)

	pollsGroup := api.Group("/polls")
	pollsGroup.POST("", middleware.RequireAuth(cfg.JWTSecret), pollsHandler.Create)
	pollsGroup.GET("/:id", middleware.OptionalAuth(cfg.JWTSecret), pollsHandler.Get)
	pollsGroup.POST(
		"/:id/vote",
		middleware.RequireAuth(cfg.JWTSecret),
		middleware.RateLimit(rdb, "vote", 30, time.Minute),
		votes.Cast(votesService),
	)
	pollsGroup.GET("/:id/results", votes.Results(votesService))
	pollsGroup.PATCH("/:id/close", middleware.RequireAuth(cfg.JWTSecret), pollsHandler.Close)
	pollsGroup.DELETE("/:id", middleware.RequireAuth(cfg.JWTSecret), pollsHandler.Delete)

	api.GET("/me/polls", middleware.RequireAuth(cfg.JWTSecret), pollsHandler.ListMine)

	router.GET("/ws/polls/:id", realtime.Serve(hub, cfg.FrontendOrigin))

	srv := &http.Server{Addr: ":" + cfg.Port, Handler: router}

	go func() {
		log.Printf("listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("shutting down...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("http shutdown: %v", err)
	}
	if err := rdb.Close(); err != nil {
		log.Printf("redis close: %v", err)
	}
	if err := mongoClient.Disconnect(shutdownCtx); err != nil {
		log.Printf("mongo disconnect: %v", err)
	}
}
