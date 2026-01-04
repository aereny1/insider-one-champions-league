package models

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
