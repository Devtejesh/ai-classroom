package main

import (
	"context"
	"log"
	"log/slog"
	"time"

	"ai-classroom/backend/config"
	"ai-classroom/backend/database"
	"ai-classroom/backend/middleware"
	"ai-classroom/backend/monitoring"
	"ai-classroom/backend/repositories"
	"ai-classroom/backend/routes"
	"ai-classroom/backend/services"

	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"

	"github.com/gin-gonic/gin"
)

func main() {

	logFile, err := monitoring.SetupLogger()
	if err != nil {
		log.Fatalf("Logger setup failed: %v", err)
	}

	defer logFile.Close()

	slog.Info("AI Classroom backend starting")

	tracerProvider, err := monitoring.SetupTracing(context.Background())
	if err != nil {
		log.Fatalf("Failed to setup tracing: %v", err)
	}

	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := tracerProvider.Shutdown(ctx); err != nil {
			slog.Error("Tracing shutdown failed", "error", err)
		}
	}()
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	db, err := database.ConnectDB(cfg)
	if err != nil {
		log.Fatalf("Database connection error: %v", err)
	}
	defer db.Close()

	log.Println("PostgreSQL connected successfully!")

	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("Database migration failed: %v", err)
	}

	log.Println("Database migrations completed successfully!")

	avatarCleanupCtx, cancelAvatarCleanup := context.WithCancel(context.Background())
	defer cancelAvatarCleanup()
	services.StartAvatarSessionCleanup(avatarCleanupCtx, db)

	jwtService := services.NewJWTService(cfg.JWTSecret)

	userRepository := repositories.NewUserRepository(db)
	emailService := services.NewEmailService(
		cfg.SMTPHost,
		cfg.SMTPPort,
		cfg.SMTPUser,
		cfg.SMTPPassword,
		cfg.EmailFrom,
	)
	authTokenService := services.NewAuthTokenService(
		userRepository,
		emailService,
		cfg.FrontendURL,
	)

	router := gin.Default()

	router.Use(otelgin.Middleware("ai-classroom-backend"))

	router.Use(middleware.MetricsMiddleware())
	router.Use(middleware.LoggingMiddleware())

	router.SetTrustedProxies(nil)
	router.Use(func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		allowedOrigins := map[string]bool{
			"http://localhost:5174":                      true,
			"http://127.0.0.1:5174":                      true,
			"https://ai-classroom-frontend.onrender.com": true,
		}

		if allowedOrigins[origin] {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
			c.Writer.Header().Set("Vary", "Origin")
		}

		c.Writer.Header().Set(
			"Access-Control-Allow-Methods",
			"GET, POST, PUT, PATCH, DELETE, OPTIONS",
		)

		c.Writer.Header().Set(
			"Access-Control-Allow-Headers",
			"Origin, Content-Type, Accept, Authorization",
		)

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	routes.SetupRoutes(
		router,
		db,
		jwtService,
		authTokenService,
	)

	log.Printf("Server starting on port %s", cfg.ServerPort)

	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Server startup failed: %v", err)
	}
}
