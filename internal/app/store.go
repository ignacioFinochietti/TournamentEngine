package app

import (
	"context"

	"tournament-engine/domain"
)

// Repository defines persistence operations executable directly or inside a transaction.
type Repository interface {
	CreatePlayer(ctx context.Context, p Player) error
	GetPlayerByID(ctx context.Context, id string) (Player, error)
	GetPlayerByHandle(ctx context.Context, handle string) (Player, error)
	ListPlayers(ctx context.Context) ([]Player, error)
	UpdatePlayerElo(ctx context.Context, playerID string, newElo int) error
	GetPlayerSportRatings(ctx context.Context, playerID string) ([]SportRating, error)
	ListSportRatingsBySport(ctx context.Context, sport string) ([]SportRating, error)
	UpsertPlayerSportRating(ctx context.Context, rating SportRating) error
	ListDistinctSports(ctx context.Context) ([]string, error)

	CreateTeam(ctx context.Context, team Team, memberIDs []string) error
	GetTeamByID(ctx context.Context, id string) (Team, error)
	ListTeams(ctx context.Context) ([]Team, error)
	GetTeamSportRating(ctx context.Context, teamID, sport string) (TeamSportRating, bool, error)
	UpsertTeamSportRating(ctx context.Context, rating TeamSportRating) error

	CreateTournament(ctx context.Context, t Tournament, playerIDs []string, matches []domain.Match) error
	CreateTeamTournament(ctx context.Context, t Tournament, teamIDs []string, matches []domain.Match) error
	GetTournamentByID(ctx context.Context, id string) (Tournament, error)
	ListTournaments(ctx context.Context) ([]Tournament, error)
	UpdateTournamentStatus(ctx context.Context, tournamentID, status, winnerID string) error
	ListTournamentPlayers(ctx context.Context, tournamentID string) ([]Player, error)
	ListTournamentTeams(ctx context.Context, tournamentID string) ([]Team, error)

	GetMatchByID(ctx context.Context, matchID string) (domain.Match, error)
	ListMatchesByTournament(ctx context.Context, tournamentID string) ([]domain.Match, error)
	UpdateMatch(ctx context.Context, m domain.Match) error

	InsertRatingChange(ctx context.Context, tournamentID string, change domain.RatingChange) error
	ListRatingHistoryByPlayer(ctx context.Context, playerID string) ([]RatingHistoryEntry, error)
	ListAllRatingHistory(ctx context.Context) ([]RatingHistoryEntry, error)
}

// Store adds atomic transaction orchestration on top of Repository.
type Store interface {
	Repository
	InTx(ctx context.Context, fn func(repo Repository) error) error
}
