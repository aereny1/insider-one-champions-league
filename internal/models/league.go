package models

import "insider-one-champions-league/internal/pkg/id"

const (
	LeagueStatusSetup         = "setup"
	LeagueStatusFixturesReady = "fixtures_ready"
	LeagueStatusSimulating    = "simulating"
	LeagueStatusCompleted     = "completed"
)

type League struct {
	ID          string
	Teams       []*Team
	Status      string
	CurrentWeek int
	Matches     [][]*Match
}

func NewLeague() *League {
	return &League{
		ID:     id.New(),
		Status: LeagueStatusSetup,
	}
}
