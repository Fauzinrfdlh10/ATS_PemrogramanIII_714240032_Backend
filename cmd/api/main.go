package main

import (
	"log"

	"backend/internal/cache"
	"backend/internal/config"
	"backend/internal/database"
	"backend/internal/middleware"
	"backend/internal/routes"

	"github.com/getsentry/sentry-go"
	"github.com/gofiber/fiber/v2"
	fiberCors "github.com/gofiber/fiber/v2/middleware/cors"
	fiberLogger "github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	cfg := config.Load()

	// Sentry
	if cfg.SentryDSN != "" {
		if err := sentry.Init(sentry.ClientOptions{Dsn: cfg.SentryDSN, Environment: cfg.AppEnv}); err != nil {
			log.Printf("sentry init failed: %v", err)
		}
	}

	// Database
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	// Workaround for GORM auto-migrate bug with uniqueIndex
	db.Exec("ALTER TABLE transaksis ADD CONSTRAINT uni_transaksis_order_id UNIQUE (order_id)")
	
	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	// Cache
	var cacheStore cache.Store
	if cfg.RedisURL != "" {
		redisStore, err := cache.NewRedisStore(cfg.RedisURL)
		if err != nil {
			log.Printf("redis connection failed, falling back to memory cache: %v", err)
			cacheStore = cache.NewMemoryStore()
		} else {
			cacheStore = redisStore
		}
	} else {
		cacheStore = cache.NewMemoryStore()
	}

	// Fiber App
	app := fiber.New(fiber.Config{
		AppName:      cfg.AppName,
		ErrorHandler: middleware.ErrorHandler,
	})

	// Global middleware
	app.Use(fiberCors.New(fiberCors.Config{
		AllowOrigins: cfg.AppOrigin,
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
	}))
	app.Use(fiberLogger.New())
	app.Use(middleware.CaptureErrors())

	// Routes
	routes.Register(app, db, cfg, cacheStore)

	log.Fatal(app.Listen(":" + cfg.AppPort))
}
