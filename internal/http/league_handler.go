package http

import (
	"encoding/json"
	"net/http"
	"time"

	"insider-one-champions-league/internal/service"
)

type LeagueHandler interface {
	HealthCheck(w http.ResponseWriter, r *http.Request)
}

type leagueHandler struct {
	service service.LeagueService
}

func NewLeagueHandler(service service.LeagueService) LeagueHandler {
	return &leagueHandler{
		service: service,
	}
}

func (l leagueHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	status := l.service.HealthCheck()
	response := healthCheckResponse{
		Status:    status,
		Timestamp: time.Now().Unix(),
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)
}
