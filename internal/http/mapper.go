package http

import "insider-one-champions-league/internal/models"

func mapTeamToTeamResponse(team *models.Team) *teamResponse {
	return &teamResponse{
		ID:   team.ID,
		Name: team.Name,
	}
}

func mapTeamStatisticsToTeamStatisticsResponse(stats *models.TeamStatistics) *teamStatisticsResponse {
	return &teamStatisticsResponse{
		WonMatchesCount:   stats.WonMatchesCount,
		LostMatchesCount:  stats.LostMatchesCount,
		DrawnMatchesCount: stats.DrawnMatchesCount,
		GoalsFor:          stats.GoalsFor,
		GoalsAgainst:      stats.GoalsAgainst,
		GoalDifference:    stats.GoalsFor - stats.GoalsAgainst,
		MatchesPlayed:     stats.WonMatchesCount + stats.LostMatchesCount + stats.DrawnMatchesCount,
	}
}

func mapTeamToTeamResponseWithStats(team *models.Team) *teamResponseWithStats {
	return &teamResponseWithStats{
		ID:         team.ID,
		Name:       team.Name,
		Statistics: mapTeamStatisticsToTeamStatisticsResponse(&team.Statistics),
	}
}

func mapTeamsToTeamResponsesWithStats(teams []*models.Team) []*teamResponseWithStats {
	responses := make([]*teamResponseWithStats, len(teams))
	for i, team := range teams {
		responses[i] = mapTeamToTeamResponseWithStats(team)
	}

	return responses
}

func mapMatchToMatchResponse(match *models.Match) *matchResponse {
	return &matchResponse{
		ID:        match.ID,
		HomeTeam:  mapTeamToTeamResponse(match.HomeTeam),
		AwayTeam:  mapTeamToTeamResponse(match.AwayTeam),
		HomeGoals: match.HomeGoals,
		AwayGoals: match.AwayGoals,
		IsPlayed:  match.IsPlayed(),
	}
}

func mapMatchesToMatchResponses(matches [][]*models.Match) [][]*matchResponse {
	responses := make([][]*matchResponse, len(matches))
	for i, weekMatches := range matches {
		weekResponses := make([]*matchResponse, len(weekMatches))
		for j, match := range weekMatches {
			weekResponses[j] = mapMatchToMatchResponse(match)
		}
		responses[i] = weekResponses
	}

	return responses
}

func mapLeagueToGetLeagueResponse(league *models.League) *leagueResponse {
	return &leagueResponse{
		ID:          league.ID,
		Teams:       mapTeamsToTeamResponsesWithStats(league.Teams),
		Status:      league.Status,
		CurrentWeek: league.CurrentWeek,
		Matches:     mapMatchesToMatchResponses(league.Matches),
	}
}
