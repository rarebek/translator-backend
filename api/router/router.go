package router

import (
	"net/http"

	"github.com/casbin/casbin/v2"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"myapp/api/resource/auth"
	"myapp/api/resource/book"
	"myapp/api/resource/health"
	"myapp/api/resource/user"
	"myapp/api/router/middleware"
	"myapp/api/router/middleware/requestlog"
	"myapp/config"
	_ "myapp/docs"
	"myapp/internal/cache"
)

func New(l *zerolog.Logger, v *validator.Validate, pool *pgxpool.Pool, cacheClient *cache.Client, enforcer *casbin.Enforcer, cfg *config.Conf) *chi.Mux {
	r := chi.NewRouter()

	// CORS middleware - allow requests from frontend
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-ID"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300, // Maximum value not ignored by any of major browsers
	}))

	// Request ID middleware (must be before request logging)
	r.Use(middleware.RequestID)

	// Request logging middleware
	r.Use(requestlog.Middleware(l))

	r.Get("/livez", health.Read)

	r.Get("/swagger/*", httpSwagger.Handler())

	// Serve swagger.json
	r.Get("/swagger/doc.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "docs/swagger.json")
	})

	r.Route("/v1", func(r chi.Router) {
		r.Use(middleware.ContentTypeJSON)

		// Initialize APIs
		userAPI := user.New(l, v, pool, enforcer, &cfg.JWT)
		authAPI := auth.New(l, v, pool, &cfg.JWT)
		bookAPI := book.New(l, v, pool)

		// Public routes (no authentication required)
		r.Post("/auth/login", userAPI.Login)
		r.Post("/auth/refresh", authAPI.Refresh)
		r.Post("/auth/logout", authAPI.Logout)

		// Protected routes (authentication required)
		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(cfg.JWT.Secret))

			// Book translation endpoints (authenticated users only)
			r.Post("/books", bookAPI.CreateBook)
			r.Get("/books", bookAPI.ListBooks)
			r.Get("/books/{id}", bookAPI.GetBook)
			r.Put("/books/{id}", bookAPI.UpdateBook)
			r.Put("/books/{id}/progress", bookAPI.UpdateBookProgress)
			r.Delete("/books/{id}", bookAPI.DeleteBook)
			r.Get("/books/{id}/sessions", bookAPI.ListBookSessions)

			// Translation session endpoints
			r.Post("/sessions", bookAPI.CreateSession)
			r.Get("/sessions/{id}/messages", bookAPI.ListSessionMessages)
			r.Delete("/sessions/{id}/chunks/{chunkIndex}", bookAPI.DeleteChunk)

			// Chat message endpoints
			r.Post("/messages", bookAPI.CreateMessage)
			r.Delete("/messages/{id}", bookAPI.DeleteMessage)

			// Admin-only routes (requires admin role and authorization)
			r.Group(func(r chi.Router) {
				r.Use(middleware.CasbinMiddleware(enforcer))

				// User management endpoints
				r.Post("/users", userAPI.CreateUser)
				r.Get("/users", userAPI.ListUsers)
				r.Get("/users/{id}", userAPI.GetUser)
				r.Put("/users/{id}", userAPI.UpdateUser)
				r.Put("/users/{id}/password", userAPI.UpdatePassword)
				r.Put("/users/{id}/roles", userAPI.AssignRoles)
				r.Put("/users/{id}/activate", userAPI.ActivateUser)
				r.Put("/users/{id}/deactivate", userAPI.DeactivateUser)
			})
		})
	})

	return r
}
