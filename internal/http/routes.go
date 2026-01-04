package http

import (
	"net/http"

	"insider-one-champions-league/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(service service.LeagueService) http.Handler {
	handler := NewLeagueHandler(service)
	router := chi.NewRouter()

	router.Use(middleware.Logger)

	router.Get("/healthz", handler.HealthCheck)

	return router
}
