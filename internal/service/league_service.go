package service

import (
	"insider-one-champions-league/internal/models"
	"insider-one-champions-league/internal/repository"
)

type LeagueService interface {
	HealthCheck() string
	GetLeague(leagueID string) (*models.League, error)
	CreateLeague() (string, error)
	GenerateFixtures(leagueID string) error
}

type leagueService struct {
	repository repository.LeagueRepository
}

func NewLeagueService(repository repository.LeagueRepository) LeagueService {
	return &leagueService{
		repository: repository,
	}
}

func (l leagueService) HealthCheck() string {
	return "OK"
}

func (l leagueService) GetLeague(leagueID string) (*models.League, error) {
	return l.repository.GetLeague(leagueID)
}

func (l leagueService) CreateLeague() (string, error) {
	league := models.NewLeague()
	err := l.repository.SaveLeague(league)
	if err != nil {
		return "", err
	}
	return league.ID, nil
}

func (l leagueService) GenerateFixtures(leagueID string) error {
	league, err := l.GetLeague(leagueID)
	if err != nil {
		return err
	}

	league.GenerateFixtures()

	return l.repository.SaveLeague(league)
}
