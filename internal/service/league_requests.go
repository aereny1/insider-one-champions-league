package service

type CreateTeamRequest struct {
	Name  string
	Power int
}

type CreateLeagueRequest struct {
	Teams []CreateTeamRequest
}
