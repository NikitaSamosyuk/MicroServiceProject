package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"github.com/yourname/order-service/internal/service"
)

func NewRouter(svc *service.OrderService, apiKey string, rateLimitPerMin int) http.Handler {
	h := NewHandler(svc)

	r := chi.NewRouter()
	r.Use(RecoveryMiddleware)
	r.Use(LoggingMiddleware)
	r.Use(SecurityHeadersMiddleware)
	r.Use(CORSMiddleware)
	r.Use(chimw.CleanPath)
	r.Use(RateLimitMiddleware(rateLimitPerMin))

	r.Get("/health", h.Health)

	r.Route("/api/orders", func(r chi.Router) {
		r.Get("/", h.List)
		r.Get("/{id}", h.Get)

		r.Group(func(r chi.Router) {
			r.Use(APIKeyMiddleware(apiKey))
			r.Post("/", h.Create)
			r.Post("/{id}/cancel", h.Cancel)
		})
	})

	return r
}
