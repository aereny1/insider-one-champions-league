package models

import (
	"math/rand"
	"time"

	"insider-one-champions-league/internal/pkg/id"
)

const (
	goalChances    = 5
	goalMultiplier = 3.0
	homeEffect     = 1.1
	awayEffect     = 0.9
)

var matchRng = rand.New(rand.NewSource(time.Now().UnixNano()))

type Match struct {
	ID        string
	HomeTeam  *Team
	AwayTeam  *Team
	HomeGoals *int
	AwayGoals *int
}

func (m *Match) IsPlayed() bool {
	return m.HomeGoals != nil && m.AwayGoals != nil
}

func NewMatch(homeTeam *Team, awayTeam *Team) *Match {
	return &Match{
		ID:       id.New(),
		HomeTeam: homeTeam,
		AwayTeam: awayTeam,
	}
}

func (m *Match) Simulate() {
	homeStrength := m.HomeTeam.GetGoalForProbability()
	awayStrength := m.AwayTeam.GetGoalForProbability()

	totalStrength := homeStrength + awayStrength
	if totalStrength == 0 {
		totalStrength = 1
	}

	homeRelativeStrength := homeStrength / totalStrength
	awayRelativeStrength := awayStrength / totalStrength

	homeExpectedGoals := goalMultiplier * homeRelativeStrength * homeEffect
	awayExpectedGoals := goalMultiplier * awayRelativeStrength * awayEffect

	homeGoals := simulateGoals(homeExpectedGoals)
	m.HomeGoals = &homeGoals
	awayGoals := simulateGoals(awayExpectedGoals)
	m.AwayGoals = &awayGoals

	m.HomeTeam.Statistics.ApplyMatchResult(homeGoals, awayGoals)
	m.AwayTeam.Statistics.ApplyMatchResult(awayGoals, homeGoals)
}

func simulateGoals(expected float64) int {
	if expected <= 0 {
		return 0
	}

	chance := expected / goalChances
	if chance > 1 {
		chance = 1
	}

	goals := 0
	for i := 0; i < goalChances; i++ {
		if matchRng.Float64() < chance {
			goals++
		}
	}
	return goals
}

func (m *Match) Reset() {
	if !m.IsPlayed() {
		return
	}

	m.HomeGoals = nil
	m.AwayGoals = nil
}
