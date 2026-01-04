package models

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
