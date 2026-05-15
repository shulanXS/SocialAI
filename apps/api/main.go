package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	echomiddleware "github.com/labstack/echo/v4/middleware"
	"github.com/redis/go-redis/v9"

	"github.com/socialai/api/internal/auth"
	"github.com/socialai/api/internal/config"
	"github.com/socialai/api/internal/repository/db"
	"github.com/socialai/api/internal/image"
	"github.com/socialai/api/internal/middleware"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("warning: no .env file found, using environment variables")
	}

	cfg := config.Load()

	ctx := context.Background()
	poolConfig, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to parse database URL: %v", err)
	}
	poolConfig.MaxConns = 20
	poolConfig.MinConns = 2
	poolConfig.MaxConnLifetime = 30 * time.Minute
	poolConfig.MaxConnIdleTime = 10 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}
	log.Println("connected to postgres")

	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisURL, Password: cfg.RedisPassword})
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Printf("warning: failed to connect to redis: %v (cache disabled)", err)
	} else {
		log.Println("connected to redis")
	}

	q := db.New(pool)

	authRepo := auth.NewRepo(q)
	authCache := auth.NewCache(rdb)
	authSvc := auth.NewService(&cfg, authRepo, authCache)
	authHandler := auth.NewHandler(authSvc, cfg.BaseURL)

	imgStorage, err := image.NewStorage(&cfg)
	if err != nil {
		log.Fatalf("failed to init storage: %v", err)
	}
	imgSvc := image.NewService(q, imgStorage)
	imgHandler := image.NewHandler(imgSvc)

	e := echo.New()
	e.HideBanner = true
	e.Use(echomiddleware.Logger())
	e.Use(echomiddleware.Recover())
	e.Use(middleware.CORSMiddleware(cfg.AllowedOrigins))
	e.Use(middleware.RequestIDMiddleware())

	// Allow large uploads (100MB max)
	e.Use(echomiddleware.BodyLimit("100M"))

	authMw := auth.AuthMiddleware(authSvc)

	api := e.Group("/api/v1")

	api.GET("/health", func(c echo.Context) error {
		status := map[string]string{"status": "ok"}
		if err := pool.Ping(c.Request().Context()); err != nil {
			status["db"] = "error"
			return c.JSON(http.StatusServiceUnavailable, status)
		}
		if err := rdb.Ping(c.Request().Context()).Err(); err != nil {
			status["redis"] = "error"
			return c.JSON(http.StatusServiceUnavailable, status)
		}
		return c.JSON(http.StatusOK, status)
	})

	authGroup := api.Group("/auth")

	registerHandler := authHandler.Register
	loginHandler := authHandler.Login
	refreshHandler := authHandler.Refresh
	logoutHandler := authHandler.Logout
	uploadHandler := imgHandler.Upload
	if rdb != nil {
		registerHandler = middleware.DefaultIPLimiter(rdb, 3, time.Minute)(authHandler.Register)
		loginHandler = middleware.DefaultIPLimiter(rdb, 2, time.Minute)(authHandler.Login)
		refreshHandler = middleware.DefaultIPLimiter(rdb, 10, time.Minute)(authHandler.Refresh)
		logoutHandler = middleware.DefaultIPLimiter(rdb, 20, time.Minute)(authHandler.Logout)
		uploadHandler = middleware.DefaultIPLimiter(rdb, 30, time.Minute)(imgHandler.Upload)
	}
	authGroup.POST("/register", registerHandler)
	authGroup.POST("/login", loginHandler)
	authGroup.POST("/refresh", refreshHandler)
	authGroup.POST("/logout", logoutHandler, authMw, auth.RequireAuth())
	authGroup.POST("/logout/all", authHandler.LogoutAll, authMw, auth.RequireAuth())

	imgGroup := api.Group("/images")

	listHandler := imgHandler.List
	if rdb != nil {
		listHandler = middleware.DefaultIPLimiter(rdb, 100, time.Minute)(imgHandler.List)
	}
	imgGroup.GET("", listHandler)
	imgGroup.GET("/:id", imgHandler.GetByID)
	imgGroup.POST("", uploadHandler, authMw, auth.RequireAuth())
	imgGroup.DELETE("/:id", imgHandler.Delete, authMw, auth.RequireAuth())

	// Serve uploaded files with privacy protection
	upload := e.Group("/uploads")
	upload.Use(authMw)
	upload.Use(middleware.PrivacyMiddleware(imgHandler))
	upload.GET("/*", image.ServeFile(cfg.UploadDir))

	go func() {
		addr := ":" + cfg.Port
		log.Printf("starting server on %s", addr)
		if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		log.Fatalf("shutdown error: %v", err)
	}
	log.Println("server stopped")
}
