package service

type LeagueService interface {
	HealthCheck() string
}

type leagueService struct{}

func NewLeagueService() LeagueService {
	return &leagueService{}
}

func (l leagueService) HealthCheck() string {
	return "OK"
}
