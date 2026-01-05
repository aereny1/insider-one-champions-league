package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	appErrors "insider-one-champions-league/internal/errors"
	"insider-one-champions-league/internal/service"

	"github.com/go-chi/chi/v5"
)

type LeagueHandler interface {
	HealthCheck(w http.ResponseWriter, r *http.Request)
	GetLeague(w http.ResponseWriter, r *http.Request)
	CreateLeague(w http.ResponseWriter, r *http.Request)
	GenerateFixtures(w http.ResponseWriter, r *http.Request)
	StartSimulation(w http.ResponseWriter, r *http.Request)
	PlayNextWeek(w http.ResponseWriter, r *http.Request)
	PlayAllWeeks(w http.ResponseWriter, r *http.Request)
	ResetSimulation(w http.ResponseWriter, r *http.Request)
	UpdateMatchResult(writer http.ResponseWriter, request *http.Request)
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

func (l leagueHandler) GetLeague(w http.ResponseWriter, r *http.Request) {
	leagueID := chi.URLParam(r, "leagueID")
	league, err := l.service.GetLeague(leagueID)
	if err != nil {
		handleError(w, err)
		return
	}

	response := mapLeagueToGetLeagueResponse(league)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)
}

func handleError(w http.ResponseWriter, err error) {
	var genericErr appErrors.GenericError
	if ok := errors.As(err, &genericErr); ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(genericErr.Status)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": genericErr.Message,
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"error": "Internal Server Error",
	})
}

func (l leagueHandler) CreateLeague(w http.ResponseWriter, r *http.Request) {
	var req createLeagueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		handleError(w, appErrors.UnprocessableEntityError)
		return
	}
	if len(req.Teams) < 2 {
		handleError(w, appErrors.NewGenericError("At least two teams are required to create a league", http.StatusBadRequest, nil))
		return
	}

	for _, team := range req.Teams {
		if team.Name == "" || team.Power <= 0 {
			handleError(w, appErrors.NewGenericError("Each team must have a valid name and power greater than zero", http.StatusBadRequest, nil))
			return
		}
	}

	requests := make([]service.CreateTeamRequest, len(req.Teams))
	for i, team := range req.Teams {
		requests[i] = service.CreateTeamRequest{
			Name:  team.Name,
			Power: team.Power,
		}
	}

	leagueID, _ := l.service.CreateLeague(requests)
	response := createLeagueResponse{
		LeagueID: leagueID,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(response)
}

func (l leagueHandler) GenerateFixtures(w http.ResponseWriter, r *http.Request) {
	leagueID := chi.URLParam(r, "leagueID")
	err := l.service.GenerateFixtures(leagueID)
	if err != nil {
		handleError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (l leagueHandler) StartSimulation(w http.ResponseWriter, r *http.Request) {
	leagueID := chi.URLParam(r, "leagueID")
	err := l.service.StartSimulation(leagueID)
	if err != nil {
		handleError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (l leagueHandler) PlayNextWeek(w http.ResponseWriter, r *http.Request) {
	leagueID := chi.URLParam(r, "leagueID")
	err := l.service.PlayNextWeek(leagueID)
	if err != nil {
		handleError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (l leagueHandler) PlayAllWeeks(w http.ResponseWriter, r *http.Request) {
	leagueID := chi.URLParam(r, "leagueID")
	err := l.service.PlayAllWeeks(leagueID)
	if err != nil {
		handleError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (l leagueHandler) ResetSimulation(w http.ResponseWriter, r *http.Request) {
	leagueID := chi.URLParam(r, "leagueID")
	err := l.service.ResetSimulation(leagueID)
	if err != nil {
		handleError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (l leagueHandler) UpdateMatchResult(writer http.ResponseWriter, request *http.Request) {
	leagueID := chi.URLParam(request, "leagueID")
	matchID := chi.URLParam(request, "matchID")

	var req updateMatchResultRequest
	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		handleError(writer, appErrors.UnprocessableEntityError)
		return
	}

	err := l.service.UpdateMatchResult(leagueID, matchID, req.HomeTeamGoals, req.AwayTeamGoals)
	if err != nil {
		handleError(writer, err)
		return
	}

	writer.WriteHeader(http.StatusNoContent)
}
