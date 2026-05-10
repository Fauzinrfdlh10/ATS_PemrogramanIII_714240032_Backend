package routes

import (
	"time"

	"backend/internal/cache"
	"backend/internal/config"
	"backend/internal/handlers"
	"backend/internal/metrics"
	"backend/internal/middleware"
	"backend/internal/repositories"
	"backend/internal/services"
	"backend/internal/utils"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func Register(app *fiber.App, db *gorm.DB, cfg config.Config, cacheStore cache.Store) {
	// Prometheus metrics
	app.Use(metrics.Middleware)
	app.Get("/metrics", metrics.Handler())

	api := app.Group("/api")

	api.Get("/health", func(c *fiber.Ctx) error {
		return utils.Success(c, fiber.StatusOK, fiber.Map{"message": "API is running"})
	})

	// --- Repositories ---
	filmRepo := repositories.NewFilmRepository(db)
	studioRepo := repositories.NewStudioRepository(db)
	jadwalRepo := repositories.NewJadwalRepository(db)
	transaksiRepo := repositories.NewTransaksiRepository(db)
	userRepo := repositories.NewUserRepository(db)
	auditLogRepo := repositories.NewAuditLogRepository(db)

	// --- Services ---
	auditService := services.NewAuditService(auditLogRepo)
	filmService := services.NewFilmService(filmRepo, cacheStore, auditService)
	studioService := services.NewStudioService(studioRepo, cacheStore, auditService)
	jadwalService := services.NewJadwalService(jadwalRepo, filmRepo, studioRepo, cacheStore, auditService)
	transaksiService := services.NewTransaksiService(db, transaksiRepo, jadwalRepo, filmRepo, studioRepo)
	authService := services.NewAuthService(cfg, userRepo)
	adminService := services.NewAdminService(db, filmService, studioService, jadwalService, transaksiService)

	// --- Handlers ---
	filmHandler := handlers.NewFilmHandler(filmService)
	studioHandler := handlers.NewStudioHandler(studioService)
	jadwalHandler := handlers.NewJadwalHandler(jadwalService)
	transaksiHandler := handlers.NewTransaksiHandler(transaksiService)
	authHandler := handlers.NewAuthHandler(authService)
	adminHandler := handlers.NewAdminHandler(adminService, auditService)

	// --- Auth config ---
	authConfig := middleware.AuthConfig{
		AccessSecret:   cfg.JWTSecret,
		AdminAllowlist: cfg.AdminAllowlist,
	}

	// --- Auth routes (public) ---
	auth := api.Group("/auth")
	auth.Post("/login", authHandler.Login)
	auth.Post("/refresh", authHandler.Refresh)

	// --- Films (public GETs, write ops require auth) ---
	films := api.Group("/films")
	films.Get("/", filmHandler.FindAll)
	films.Get("/:id", filmHandler.FindByID)
	films.Post("/", filmHandler.Create)
	films.Put("/:id", filmHandler.Update)
	films.Delete("/:id", filmHandler.Delete)
	films.Post("/:id/restore", filmHandler.Restore)

	// --- Studios (public GETs, write ops require auth) ---
	studios := api.Group("/studios")
	studios.Get("/", studioHandler.FindAll)
	studios.Get("/:id", studioHandler.FindByID)
	studios.Post("/", studioHandler.Create)
	studios.Put("/:id", studioHandler.Update)
	studios.Delete("/:id", studioHandler.Delete)
	studios.Post("/:id/restore", studioHandler.Restore)

	// --- Jadwals (public GETs, write ops require auth) ---
	jadwals := api.Group("/jadwals")
	jadwals.Get("/", jadwalHandler.FindAll)
	jadwals.Get("/:id", jadwalHandler.FindByID)
	jadwals.Post("/", jadwalHandler.Create)
	jadwals.Put("/:id", jadwalHandler.Update)
	jadwals.Delete("/:id", jadwalHandler.Delete)
	jadwals.Post("/:id/restore", jadwalHandler.Restore)

	// --- Transaksis (public GETs, write ops require auth) ---
	transaksis := api.Group("/transaksis")
	transaksis.Get("/", transaksiHandler.FindAll)
	transaksis.Get("/:id", transaksiHandler.FindByID)
	transaksis.Post("/", transaksiHandler.Create)
	transaksis.Put("/:id", transaksiHandler.Update)
	transaksis.Delete("/:id", transaksiHandler.Delete)

	// --- Admin routes (auth + admin role required) ---
	admin := api.Group("/admin",
		middleware.RequireAuth(authConfig),
		middleware.RequireRole("admin"),
		middleware.RateLimit(30, 1*time.Minute),
	)
	admin.Post("/seed/run", adminHandler.RunSeed)
	admin.Post("/import", adminHandler.ImportJSON)
	admin.Get("/metrics", adminHandler.Metrics)
	admin.Get("/audit-logs", adminHandler.AuditLogs)
}
