package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"myapp/api/resource/authorization"
	"myapp/api/resource/book"
	"myapp/api/resource/health"
	"myapp/api/router/middleware"
	"myapp/api/router/middleware/requestlog"
	_ "myapp/docs"
	"myapp/internal/cache"
)

func New(l *zerolog.Logger, v *validator.Validate, db *pgx.Conn, cacheClient *cache.Client) *chi.Mux {
	r := chi.NewRouter()

	r.Get("/livez", health.Read)

	r.Get("/swagger/*", httpSwagger.Handler())

	// Serve swagger.json
	r.Get("/swagger/doc.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "docs/swagger.json")
	})

	r.Route("/v1", func(r chi.Router) {
		r.Use(middleware.RequestID)
		r.Use(middleware.ContentTypeJSON)

		// Authentication routes
		authAPI := authorization.New(l, v, db, cacheClient)
		r.Method(http.MethodPost, "/auth/register", requestlog.NewHandler(authAPI.Register, l))
		r.Method(http.MethodPost, "/auth/verify-otp", requestlog.NewHandler(authAPI.VerifyOTP, l))
		r.Method(http.MethodPost, "/auth/resend-otp", requestlog.NewHandler(authAPI.ResendOTP, l))

		// Book routes
		bookAPI := book.New(l, v, db)
		r.Method(http.MethodGet, "/books", requestlog.NewHandler(bookAPI.List, l))
		r.Method(http.MethodPost, "/books", requestlog.NewHandler(bookAPI.Create, l))
		r.Method(http.MethodDelete, "/books", requestlog.NewHandler(bookAPI.DeleteAll, l))
		r.Method(http.MethodGet, "/books/{id}", requestlog.NewHandler(bookAPI.Read, l))
		r.Method(http.MethodPut, "/books/{id}", requestlog.NewHandler(bookAPI.Update, l))
		r.Method(http.MethodDelete, "/books/{id}", requestlog.NewHandler(bookAPI.Delete, l))
	})

	return r
}
