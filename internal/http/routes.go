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

	router.Route("/v1/leagues", func(r chi.Router) {
		r.Post("/", handler.CreateLeague)
		r.Get("/{leagueID}", handler.GetLeague)
		r.Post("/{leagueID}/fixtures", handler.GenerateFixtures)
		r.Post("/{leagueID}/simulation", handler.StartSimulation)
		r.Post("/{leagueID}/simulation/weeks/next", handler.PlayNextWeek)
		r.Post("/{leagueID}/simulation/weeks", handler.PlayAllWeeks)
		r.Delete("/{leagueID}/simulation", handler.ResetSimulation)
		r.Patch("/{leagueID}/simulation", handler.ResetSimulation)
		r.Patch("/{leagueID}/matches/{matchID}", handler.UpdateMatchResult)
	})

	return router
}
