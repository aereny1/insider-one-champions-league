package repository

import (
	"sync"

	"insider-one-champions-league/internal/errors"
	"insider-one-champions-league/internal/models"
)

type InMemoryLeagueRepository struct {
	mu   sync.RWMutex
	data map[string]*models.League
}

func NewInMemoryLeagueRepository() LeagueRepository {
	return &InMemoryLeagueRepository{
		data: make(map[string]*models.League),
	}
}

func (r *InMemoryLeagueRepository) GetLeague(leagueID string) (*models.League, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	league, exists := r.data[leagueID]
	if !exists {
		return nil, errors.NotFoundError
	}

	return league, nil
}

func (r *InMemoryLeagueRepository) SaveLeague(league *models.League) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.data[league.ID] = league
	return nil
}

func (r *InMemoryLeagueRepository) UpdateLeagueStatus(id string, status string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	league, exists := r.data[id]
	if !exists {
		return errors.NotFoundError
	}

	league.Status = status
	return nil
}
