package repository

import "insider-one-champions-league/internal/models"

type LeagueRepository interface {
	GetLeague(leagueID string) (*models.League, error)
	SaveLeague(league *models.League) error
	UpdateLeagueStatus(id string, status string) error
}
