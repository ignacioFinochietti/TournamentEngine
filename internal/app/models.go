package app

import (
	"time"

	"tournament-engine/domain"
)

const (
	TournamentStatusActive      = "active"
	TournamentStatusCompleted   = "completed"
	ParticipantTypeIndividual   = "individual"
	ParticipantTypeTeam         = "team"
)

// Player represents a registered competitor with a persistent Elo rating.
type Player struct {
	ID        string
	Handle    string
	Name      string
	Elo       int
	CreatedAt time.Time
}

// Team represents a multi-player squad whose effective Elo can derive from its members.
type Team struct {
	ID        string
	Name      string
	Elo       int
	Members   []Player
	CreatedAt time.Time
}

// TeamSportRating persists a team's Elo rating for a specific normalized sport.
type TeamSportRating struct {
	TeamID    string
	Sport     string
	Elo       int
	UpdatedAt time.Time
}

// Tournament stores tournament configuration, lifecycle status, and optional champion.
type Tournament struct {
	ID              string
	Name            string
	Sport           string
	Format          domain.Format
	ParticipantType string
	UpdateMemberElo bool
	NumGroups       int
	KFactor         float64
	Status          string
	WinnerID        string
	CreatedAt       time.Time
}

// TournamentDetail aggregates a tournament with its seeded players/teams, matches, and tables.
type TournamentDetail struct {
	Tournament     Tournament
	Players        []Player
	Teams          []Team
	Matches        []domain.Match
	Standings      []domain.Standing
	GroupStandings map[string][]domain.Standing
}

// SportRating persists a player's independent Elo rating for a specific normalized sport.
type SportRating struct {
	PlayerID  string
	Sport     string
	Elo       int
	UpdatedAt time.Time
}

// SportRatingSummary aggregates a player's Elo rating and match record within one sport.
type SportRatingSummary struct {
	Sport string
	Elo   int
	Stats PlayerStats
}

// RatingHistoryEntry represents a persisted Elo rating mutation linked to a tournament and match.
type RatingHistoryEntry struct {
	ID           int64
	TournamentID string
	Sport        string
	domain.RatingChange
}

// PlayerStats summarizes a player's confirmed match record across all tournaments.
type PlayerStats struct {
	Played  int
	Wins    int
	Draws   int
	Losses  int
	WinRate float64
}

// LeaderboardEntry pairs a ranked player with their aggregated stats.
type LeaderboardEntry struct {
	Rank   int
	Player Player
	Stats  PlayerStats
}

// PlayerProfile is the shareable public view of a player's ranking, record, and Elo history.
type PlayerProfile struct {
	Rank          int
	Player        Player
	Stats         PlayerStats
	SportRatings  []SportRatingSummary
	RatingHistory []RatingHistoryEntry
}

// CreatePlayerInput defines parameters to register a new player.
type CreatePlayerInput struct {
	Handle     string
	Name       string
	InitialElo int
}

// CreateTeamInput defines parameters to create a multi-player team.
type CreateTeamInput struct {
	Name      string
	MemberIDs []string
}

// CreateTournamentInput defines parameters to create and schedule an individual or team tournament.
type CreateTournamentInput struct {
	Name            string
	Sport           string
	Format          domain.Format
	PlayerIDs       []string
	TeamIDs         []string
	UpdateMemberElo *bool
	NumGroups       int
	KFactor         float64
	SeedByElo       bool
}

// ReportMatchInput defines parameters for a participant submitting a match score.
type ReportMatchInput struct {
	TournamentID string
	MatchID      string
	ReporterID   string
	ScoreA       int
	ScoreB       int
}

// ResolveDisputeInput defines parameters for an organizer settling a disputed match.
type ResolveDisputeInput struct {
	TournamentID string
	MatchID      string
	ScoreA       int
	ScoreB       int
}

// MatchUpdateOutput describes the full transactional outcome of mutating a match.
type MatchUpdateOutput struct {
	Match              domain.Match
	AdvancedMatch      *domain.Match
	RatingChanges      []domain.RatingChange
	TournamentStatus   string
	TournamentWinnerID string
}
