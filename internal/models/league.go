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
		Teams:  GetDefaultTeams(),
	}
}

func rotateCircle(teams []*Team) {
	n := len(teams)
	if n <= 2 {
		return
	}

	last := teams[n-1]

	for i := n - 2; i >= 1; i-- {
		teams[i+1] = teams[i]
	}

	teams[1] = last
}

func pairAt(teams []*Team, matchIdx int) (*Team, *Team) {
	a := teams[matchIdx]
	b := teams[len(teams)-1-matchIdx]
	return a, b
}

func chooseHomeAway(a, b *Team, round int) (*Team, *Team) {
	flip := (round % 2) == 1

	if !flip {
		return a, b
	}
	return b, a
}

// GenerateFixtures generates the fixtures for the league, using the double round-robin,
// as described here: https://en.wikipedia.org/wiki/Round-robin_tournament#Scheduling_algorithm
func (l *League) GenerateFixtures() {
	teams := make([]*Team, len(l.Teams))
	copy(teams, l.Teams)

	if len(teams)%2 == 1 {
		teams = append(teams, nil)
	}

	teamCount := len(teams)
	rounds := teamCount - 1
	matchesPerRound := teamCount / 2
	totalRounds := rounds * 2

	l.Matches = make([][]*Match, totalRounds)

	for round := 0; round < rounds; round++ {
		first := make([]*Match, 0, matchesPerRound)
		second := make([]*Match, 0, matchesPerRound)

		for m := 0; m < matchesPerRound; m++ {
			a, b := pairAt(teams, m)
			if a == nil || b == nil {
				continue
			}

			home, away := chooseHomeAway(a, b, round)
			first = append(first, NewMatch(home, away))
			second = append(second, NewMatch(away, home))
		}

		l.Matches[round] = first
		l.Matches[round+rounds] = second

		rotateCircle(teams)
	}

	l.Status = LeagueStatusFixturesReady
}
