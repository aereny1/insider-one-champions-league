package models

import "insider-one-champions-league/internal/pkg/id"

type Match struct {
	ID        string
	HomeTeam  *Team
	AwayTeam  *Team
	HomeGoals *int
	AwayGoals *int
}

func (match *Match) IsPlayed() bool {
	return match.HomeGoals != nil && match.AwayGoals != nil
}

func NewMatch(homeTeam *Team, awayTeam *Team) *Match {
	return &Match{
		ID:       id.New(),
		HomeTeam: homeTeam,
		AwayTeam: awayTeam,
	}
}
