package models

import (
	"insider-one-champions-league/internal/pkg/id"
)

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

func (s *TeamStatistics) LeagueScore() int {
	return s.WonMatchesCount*3 + s.DrawnMatchesCount
}

func (s *TeamStatistics) MatchesPlayed() int {
	return s.WonMatchesCount + s.LostMatchesCount + s.DrawnMatchesCount
}

func (s *TeamStatistics) GoalDifference() int {
	return s.GoalsFor - s.GoalsAgainst
}

func (t *Team) GetGoalForProbability() float64 {
	return float64(t.Power) / 100.0
}

func NewTeam(name string, power int) *Team {
	return &Team{
		ID:    id.New(),
		Name:  name,
		Power: power,
	}
}
