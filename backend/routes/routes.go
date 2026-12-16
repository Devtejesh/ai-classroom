package routes

import (
	"database/sql"
	"os"

	"ai-classroom/backend/handlers"
	"ai-classroom/backend/middleware"
	"ai-classroom/backend/repositories"
	"ai-classroom/backend/services"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func SetupRoutes(
	router *gin.Engine,
	db *sql.DB,
	jwtService *services.JWTService,
	authTokenService *services.AuthTokenService,
) {

	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	healthHandler := handlers.NewHealthHandler(db)

	userRepository := repositories.NewUserRepository(db)
	userService := services.NewUserService(userRepository)

	authHandler := handlers.NewAuthHandler(
		userService,
		jwtService,
		authTokenService,
	)

	learningRepository := repositories.NewLearningRepository(db)
	learningService := services.NewLearningService(learningRepository)
	learningHandler := handlers.NewLearningHandler(learningService)

	// New AI Job Handler
	aiJobHandler := handlers.NewAIJobHandler(db)

	api := router.Group("/api")
	api.GET("/youtube/search", middleware.AuthMiddleware(jwtService, db), handlers.NewYouTubeSearchHandler())

	// Authenticated group study rooms; separate from the AI and avatar services.
	handlers.RegisterWatchPartyRoutes(api.Group("/watch-party", middleware.AuthMiddleware(jwtService, db)), db)
	handlers.RegisterCareerHubRoutes(api.Group("/career-hub", middleware.AuthMiddleware(jwtService, db)), db)
	if os.Getenv("BANKING_ARENA_ENABLED") == "true" {
		handlers.RegisterBankingArenaRoutes(api.Group("/banking", middleware.AuthMiddleware(jwtService, db)), db)
	}

	// Voice sessions share the existing authenticated user identity.
	avatarHandler := handlers.NewAvatarHandler(db)
	avatar := api.Group("/avatar", middleware.AuthMiddleware(jwtService, db))
	avatar.POST("/sessions", avatarHandler.Create)
	avatar.POST("/resume", avatarHandler.ExtractResumeV8)
	avatar.GET("/sessions", avatarHandler.List)
	avatar.GET("/sessions/:id", avatarHandler.Get)
	avatar.PATCH("/sessions/:id/context", avatarHandler.UpdateTimestamp)
	avatar.DELETE("/sessions/:id", avatarHandler.End)

	internalAvatar := api.Group("/internal/avatar", avatarHandler.InternalAuth)
	internalAvatar.POST("/sessions/:id/claim", avatarHandler.Claim)
	internalAvatar.GET("/sessions/:id", avatarHandler.WorkerStatus)
	internalAvatar.POST("/sessions/:id/report", avatarHandler.SaveReport)
	internalAvatar.POST("/sessions/:id/end", avatarHandler.WorkerEnd)

	{
		api.GET("/health", healthHandler.Check)

		auth := api.Group("/auth")

		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST(
				"/resend-verification",
				authHandler.ResendVerification,
			)

			auth.POST(
				"/verify-email",
				authHandler.VerifyEmail,
			)
			auth.POST("/forgot-password", authHandler.ForgotPassword)
			auth.POST("/reset-password", authHandler.ResetPassword)

			auth.GET(
				"/profile",
				middleware.AuthMiddleware(jwtService, db),
				authHandler.GetProfile,
			)
		}

		learning := api.Group("/learning")

		learning.Use(
			middleware.AuthMiddleware(jwtService, db),
		)

		{
			learning.POST(
				"/notes/:id/share",
				learningHandler.ShareNote,
			)

			learning.DELETE(
				"/notes/:id/share",
				learningHandler.StopSharingNote,
			)

			learning.GET(
				"/shared-notes/:token",
				learningHandler.GetSharedNote,
			)

			learning.POST(
				"/sessions",
				learningHandler.CreateSession,
			)

			learning.POST(
				"/notes",
				learningHandler.CreateNote,
			)

			learning.GET(
				"/notes",
				learningHandler.GetNotes,
			)

			learning.DELETE(
				"/notes/:id",
				learningHandler.DeleteNote,
			)
			// New background AI job routes

			learning.POST(
				"/ai-jobs",
				aiJobHandler.Create,
			)

			learning.GET(
				"/ai-jobs",
				aiJobHandler.List,
			)

			learning.PATCH("/ai-jobs/:id", aiJobHandler.Control)
			learning.DELETE("/ai-jobs/:id", aiJobHandler.Delete)
			learning.GET(
				"/ai-jobs/:id",
				aiJobHandler.Get,
			)
		}
	}
}
