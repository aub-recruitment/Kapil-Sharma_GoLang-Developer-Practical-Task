/*
Package main is the entry point for the Subscription-Based Streaming Platform API.

This backend service provides a complete solution for video streaming platforms with:
  - JWT-based authentication with refresh token rotation
  - Multi-tier subscription plans (Free, Basic, Premium)
  - Content access control based on subscription level
  - Watch history tracking with resume functionality
  - Device session management with concurrent streaming limits
  - Rate limiting for abuse protection
  - Content recommendations based on viewing history

Architecture:
  - Layered architecture: Handlers -> Services -> Models -> Database
  - Chi router for HTTP routing with middleware support
  - GORM ORM for database operations (SQLite/PostgreSQL)
  - Custom validation for request data
  - Configurable via environment variables
*/
package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	"github.com/streaming-platform/internal/config"
	"github.com/streaming-platform/internal/database"
	"github.com/streaming-platform/internal/handlers"
	customMiddleware "github.com/streaming-platform/internal/middleware"
	"github.com/streaming-platform/internal/services"
	"github.com/streaming-platform/internal/utils"
	"github.com/streaming-platform/pkg/jwt"
)

// main initializes and starts the streaming platform API server.
// It sets up database connections, initializes all services, configures
// routing with appropriate middleware, and starts the HTTP server.
func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Connect to database
	if err := database.Connect(cfg.DatabaseURL); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	// Run migrations
	if err := database.Migrate(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize JWT manager
	jwtManager := jwt.NewJWTManager(cfg.JWTSecret, cfg.JWTExpiryHours, cfg.JWTRefreshExpiryDays)

	// Initialize services
	authService := services.NewAuthService(jwtManager)
	subscriptionService := services.NewSubscriptionService()
	contentService := services.NewContentService()
	watchHistoryService := services.NewWatchHistoryService()

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	subscriptionHandler := handlers.NewSubscriptionHandler(subscriptionService)
	contentHandler := handlers.NewContentHandler(contentService, subscriptionService)
	watchHistoryHandler := handlers.NewWatchHistoryHandler(watchHistoryService)

	// Create router
	r := chi.NewRouter()

	// Global middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Timeout(60 * time.Second))

	// CORS
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		utils.RespondWithSuccess(w, http.StatusOK, "Service is healthy", map[string]string{
			"status": "ok",
			"time":   time.Now().Format(time.RFC3339),
		})
	})

	// API v1
	r.Route("/api/v1", func(r chi.Router) {
		// Public routes (no auth required)
		r.Group(func(r chi.Router) {
			// Rate limiting for anonymous users
			r.Use(httprate.LimitByIP(cfg.AnonRateLimit, time.Hour))

			// Auth
			r.Post("/auth/register", authHandler.Register)
			r.Post("/auth/login", authHandler.Login)
			r.Post("/auth/refresh", authHandler.RefreshToken)

			// Public plans
			r.Get("/plans", subscriptionHandler.GetAllPlans)
			r.Get("/plans/{id}", subscriptionHandler.GetPlanByID)

			// Public content
			r.Get("/content/public", contentHandler.GetPublicContent)
			r.Get("/content/featured", contentHandler.GetFeaturedContent)
			r.Get("/genres", contentHandler.GetAllGenres)

			// Content browsing (optionally authenticated)
			r.Group(func(r chi.Router) {
				r.Use(customMiddleware.OptionalAuthMiddleware(jwtManager))
				r.Get("/content", contentHandler.ListContent)
				r.Get("/content/{id}", contentHandler.GetContentByID)
			})
		})

		// Protected routes (auth required)
		r.Group(func(r chi.Router) {
			r.Use(customMiddleware.AuthMiddleware(jwtManager))
			// Rate limiting for authenticated users
			r.Use(httprate.Limit(
				cfg.UserRateLimit,
				time.Hour,
				httprate.WithKeyFuncs(func(r *http.Request) (string, error) {
					user := customMiddleware.GetUserFromContext(r.Context())
					if user != nil {
						return user.ID.String(), nil
					}
					return "", nil
				}),
			))

			// User profile
			r.Get("/users/profile", authHandler.GetProfile)
			r.Put("/users/profile", authHandler.UpdateProfile)
			r.Post("/users/change-password", authHandler.ChangePassword)

			// Subscriptions
			r.Post("/subscriptions", subscriptionHandler.Subscribe)
			r.Get("/subscriptions", subscriptionHandler.GetMySubscriptions)
			r.Get("/subscriptions/active", subscriptionHandler.GetActiveSubscription)
			r.Post("/subscriptions/{id}/cancel", subscriptionHandler.CancelSubscription)

			// Sessions
			r.Post("/sessions", subscriptionHandler.RegisterSession)
			r.Get("/sessions", subscriptionHandler.GetActiveSessions)
			r.Delete("/sessions/{deviceId}", subscriptionHandler.RemoveSession)

			// Content streaming
			r.Get("/content/{id}/stream", contentHandler.StreamContent)

			// Watch history
			r.Post("/watch-history/progress", watchHistoryHandler.UpdateProgress)
			r.Get("/watch-history", watchHistoryHandler.GetWatchHistory)
			r.Get("/watch-history/continue", watchHistoryHandler.GetContinueWatching)
			r.Get("/watch-history/recent", watchHistoryHandler.GetRecentlyWatched)
			r.Get("/watch-history/completed", watchHistoryHandler.GetCompletedContent)
			r.Delete("/watch-history/{id}", watchHistoryHandler.DeleteWatchHistory)
			r.Get("/watch-history/recommendations", watchHistoryHandler.GetRecommendations)
			r.Get("/watch-history/content/{contentId}", watchHistoryHandler.GetContentProgress)
		})

		// Admin routes
		r.Group(func(r chi.Router) {
			r.Use(customMiddleware.AuthMiddleware(jwtManager))
			r.Use(customMiddleware.AdminMiddleware)

			// Plan management
			r.Post("/admin/plans", subscriptionHandler.CreatePlan)
			r.Put("/admin/plans/{id}", subscriptionHandler.UpdatePlan)
			r.Delete("/admin/plans/{id}", subscriptionHandler.DeletePlan)

			// Genre management
			r.Post("/admin/genres", contentHandler.CreateGenre)

			// Content management
			r.Post("/admin/content", contentHandler.CreateContent)
			r.Put("/admin/content/{id}", contentHandler.UpdateContent)
			r.Delete("/admin/content/{id}", contentHandler.DeleteContent)

			// Season and episode management
			r.Post("/admin/content/{id}/seasons", contentHandler.CreateSeason)
			r.Post("/admin/seasons/{seasonId}/episodes", contentHandler.CreateEpisode)
		})
	})

	// Start server
	addr := ":" + cfg.Port
	log.Printf("Server starting on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
