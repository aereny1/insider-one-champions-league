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
			Power: 60,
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
			Power: 70,
		},
	}
}

func (s *TeamStatistics) ApplyMatchResult(goalsFor int, goalsAgainst int) {
	s.GoalsFor += goalsFor
	s.GoalsAgainst += goalsAgainst

	if goalsFor > goalsAgainst {
		s.WonMatchesCount++
	} else if goalsFor < goalsAgainst {
		s.LostMatchesCount++
	} else {
		s.DrawnMatchesCount++
	}
}

func (s *TeamStatistics) RevertMatchResult(goalsFor int, goalsAgainst int) {
	s.GoalsFor -= goalsFor
	s.GoalsAgainst -= goalsAgainst

	if goalsFor > goalsAgainst {
		s.WonMatchesCount--
	} else if goalsFor < goalsAgainst {
		s.LostMatchesCount--
	} else {
		s.DrawnMatchesCount--
	}
}

func (s *TeamStatistics) Reset() {
	s.WonMatchesCount = 0
	s.LostMatchesCount = 0
	s.DrawnMatchesCount = 0
	s.GoalsFor = 0
	s.GoalsAgainst = 0
}

func (t *Team) GetGoalForProbability() float64 {
	return float64(t.Power) / 100.0
}
