package http

type healthCheckResponse struct {
	Status    string `json:"status"`
	Timestamp int64  `json:"timestamp"`
}

type teamStatisticsResponse struct {
	WonMatchesCount   int `json:"won_matches_count"`
	LostMatchesCount  int `json:"lost_matches_count"`
	DrawnMatchesCount int `json:"drawn_matches_count"`
	GoalsFor          int `json:"goals_for"`
	GoalsAgainst      int `json:"goals_against"`
	GoalDifference    int `json:"goal_difference"`
	MatchesPlayed     int `json:"matches_played"`
	LeagueScore       int `json:"league_score"`
}

type teamResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type teamResponseWithStats struct {
	ID         string                  `json:"id"`
	Name       string                  `json:"name"`
	Statistics *teamStatisticsResponse `json:"statistics"`
}

type matchResponse struct {
	ID        string        `json:"id"`
	HomeTeam  *teamResponse `json:"home_team"`
	AwayTeam  *teamResponse `json:"away_team"`
	HomeGoals *int          `json:"home_goals"`
	AwayGoals *int          `json:"away_goals"`
	IsPlayed  bool          `json:"is_played"`
}

type leagueResponse struct {
	ID          string                   `json:"id"`
	Teams       []*teamResponseWithStats `json:"teams,omitempty"`
	Status      string                   `json:"status"`
	CurrentWeek int                      `json:"current_week"`
	Matches     [][]*matchResponse       `json:"matches,omitempty"`
}

type createLeagueResponse struct {
	LeagueID string `json:"league_id"`
}

type updateMatchResultRequest struct {
	HomeTeamGoals int `json:"home_team_goals"`
	AwayTeamGoals int `json:"away_team_goals"`
}

type createTeamRequest struct {
	Name  string `json:"name"`
	Power int    `json:"power"`
}

type createLeagueRequest struct {
	Teams []createTeamRequest `json:"teams"`
}
