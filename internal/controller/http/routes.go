package http

import (
	"order-service/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func SetupRouter(orderService service.OrderService) *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	orderHandler := NewOrderHandler(orderService)

	r.Route("/api/v1/orders", func(r chi.Router) {
		r.Post("/", orderHandler.CreateOrder)
		r.Get("/{id}", orderHandler.GetOrder)
		r.Patch("/{id}/process", orderHandler.ProcessOrder)
	})

	return r
}
