package models

import "insider-one-champions-league/internal/pkg/id"

type TeamStatistics struct {
	WonMatchesCount   int
	LostMatchesCount  int
	DrawnMatchesCount int
	GoalsFor          int
	GoalsAgainst      int
}

type Team struct {
	ID         string
	Name       string
	Statistics TeamStatistics
	Power      int
}

func GetDefaultTeams() []*Team {
	return []*Team{
		{
			ID:    id.New(),
			Name:  "Liverpool",
			Power: 85,
		},
		{
			ID:    id.New(),
			Name:  "Manchester City",
			Power: 90,
		},
		{
			ID:    id.New(),
			Name:  "Chelsea",
			Power: 80,
		},
		{
			ID:    id.New(),
			Name:  "Arsenal",
			Power: 75,
		},
	}
}
