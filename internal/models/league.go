package models

type League struct {
	ID          string
	Teams       []*Team
	Status      string
	CurrentWeek int
	Matches     [][]*Match
}
