package server

import (
    "backend/internal/config"
    "backend/internal/handler"
    "backend/internal/repository"
    "backend/internal/service"

    "github.com/go-chi/chi/v5"
    "github.com/go-chi/chi/v5/middleware"
    "github.com/go-chi/cors"
    httpSwagger "github.com/swaggo/http-swagger"
    "gorm.io/gorm"
)

func NewRouter(db *gorm.DB, cfg config.Config) chi.Router {
	r := chi.NewRouter()

	// Core middlewares
    r.Use(middleware.RequestID)
    r.Use(middleware.RealIP)
    r.Use(middleware.Logger)
    r.Use(middleware.Recoverer)
    r.Use(middleware.Timeout(60_000_000_000)) // 60s
    r.Use(cors.Handler(cors.Options{
        AllowedOrigins:   []string{"*"},
        AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
        AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token", "X-Requested-With", "Range"},
        ExposedHeaders:   []string{"Link", "Content-Length", "Content-Range"},
        AllowCredentials: false,
        MaxAge:           300, // Maximum value not ignored by any of major browsers
    }))

	// Group all API routes under a common prefix
    r.Route(cfg.APIPrefix, func(r chi.Router) {
		// Health endpoints
		hh := handler.NewHealthHandler()
		r.Get("/health", hh.Liveness)

		// Swagger UI (requires docs package; generated via swag init)
		r.Get("/swagger/*", httpSwagger.WrapHandler)

        // API v1
        r.Route("/api/v1", func(r chi.Router) {
            userRepo := repository.NewUserRepository(db)
            userSvc := service.NewUserService(userRepo)
			uh := handler.NewUserHandler(userSvc)

			r.Get("/users", uh.List)
			r.Post("/users", uh.Create)
			r.Get("/users/{id}", uh.GetByID)

			narrationRepo := repository.NewNarrationRepository(db)
			narrationSvc := service.NewNarrationService(narrationRepo)
			nh := handler.NewNarrationHandler(narrationSvc, cfg.UploadDir)

			 r.Get("/narrations", nh.List)
			 r.Get("/narrations/{id}", nh.GetByID)
			 r.Get("/narrations/{id}/audio", nh.Audio)
			 r.Get("/narrations/{id}/transcript", nh.Transcript)
			 r.Post("/narrations", nh.Create)
        })
    })

	return r

}
