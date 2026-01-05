package service

import (
	appErrors "insider-one-champions-league/internal/errors"
	"insider-one-champions-league/internal/models"
	"insider-one-champions-league/internal/repository"
)

type LeagueService interface {
	HealthCheck() string
	GetLeague(leagueID string) (*models.League, error)
	CreateLeague(teams []CreateTeamRequest) (string, error)
	GenerateFixtures(leagueID string) error
	StartSimulation(leagueID string) error
	PlayNextWeek(leagueID string) error
	PlayAllWeeks(leagueID string) error
	ResetSimulation(leagueID string) error
	UpdateMatchResult(leagueID string, matchID string, homeTeamGoals int, awayTeamGoals int) error
}

type leagueService struct {
	repository repository.LeagueRepository
}

func NewLeagueService(repository repository.LeagueRepository) LeagueService {
	return &leagueService{
		repository: repository,
	}
}

func (l leagueService) HealthCheck() string {
	return "OK"
}

func (l leagueService) GetLeague(leagueID string) (*models.League, error) {
	return l.repository.GetLeague(leagueID)
}

func (l leagueService) CreateLeague(teamRequests []CreateTeamRequest) (string, error) {
	teams := make([]*models.Team, len(teamRequests))
	for i, teamReq := range teamRequests {
		teams[i] = models.NewTeam(teamReq.Name, teamReq.Power)
	}

	league := models.NewLeague(teams)
	err := l.repository.SaveLeague(league)
	if err != nil {
		return "", err
	}
	return league.ID, nil
}

func (l leagueService) GenerateFixtures(leagueID string) error {
	league, err := l.GetLeague(leagueID)
	if err != nil {
		return err
	}

	league.GenerateFixtures()

	return l.repository.SaveLeague(league)
}

func (l leagueService) StartSimulation(leagueID string) error {
	league, err := l.repository.GetLeague(leagueID)
	if err != nil {
		return err
	}

	if league.Status != models.LeagueStatusFixturesReady {
		return appErrors.NewGenericError("league not ready for simulation", 400, nil)
	}

	return l.repository.UpdateLeagueStatus(leagueID, models.LeagueStatusSimulating)
}

func (l leagueService) PlayNextWeek(leagueID string) error {
	league, err := l.repository.GetLeague(leagueID)
	if err != nil {
		return err
	}

	if league.Status != models.LeagueStatusSimulating {
		return appErrors.NewGenericError("league is not in simulating status", 400, nil)
	}

	err = league.SimulateNextWeek()
	if err != nil {
		return err
	}

	err = l.repository.SaveLeague(league)
	if err != nil {
		return err
	}

	return nil
}

func (l leagueService) PlayAllWeeks(leagueID string) error {
	league, err := l.repository.GetLeague(leagueID)
	if err != nil {
		return err
	}

	if league.Status != models.LeagueStatusSimulating {
		return appErrors.NewGenericError("league is not in simulating status", 400, nil)
	}

	err = league.SimulateAllWeeks()
	if err != nil {
		return err
	}

	err = l.repository.SaveLeague(league)
	if err != nil {
		return err
	}

	return nil
}

func (l leagueService) ResetSimulation(leagueID string) error {
	league, err := l.repository.GetLeague(leagueID)
	if err != nil {
		return err
	}

	league.ResetSimulation()

	err = l.repository.SaveLeague(league)
	if err != nil {
		return err
	}

	return nil
}

func (l leagueService) UpdateMatchResult(leagueID string, matchID string, homeTeamGoals int, awayTeamGoals int) error {
	league, err := l.repository.GetLeague(leagueID)
	if err != nil {
		return err
	}

	match, err := league.GetMatchByID(matchID)
	if err != nil {
		return err
	}

	if match.IsPlayed() {
		match.HomeTeam.Statistics.RevertMatchResult(*match.HomeGoals, *match.AwayGoals)
		match.AwayTeam.Statistics.RevertMatchResult(*match.AwayGoals, *match.HomeGoals)
	}

	match.HomeGoals = &homeTeamGoals
	match.AwayGoals = &awayTeamGoals

	match.HomeTeam.Statistics.ApplyMatchResult(homeTeamGoals, awayTeamGoals)
	match.AwayTeam.Statistics.ApplyMatchResult(awayTeamGoals, homeTeamGoals)
	err = l.repository.SaveLeague(league)
	if err != nil {
		return err
	}

	return nil
}
