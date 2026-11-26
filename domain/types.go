// Package domain provides pure tournament scheduling, match state transitions,
// and Elo rating calculation rules with zero external dependencies.
package domain

import "time"

// Format defines the competition structure for a tournament.
type Format string

const (
	FormatSingleElimination Format = "single_elimination"
	FormatLeague            Format = "league"
	FormatGroups            Format = "groups"
)

// MatchStatus tracks the lifecycle state of a match.
type MatchStatus string

const (
	StatusScheduled MatchStatus = "scheduled"
	StatusReported  MatchStatus = "reported"
	StatusConfirmed MatchStatus = "confirmed"
	StatusDisputed  MatchStatus = "disputed"
)

// Slot identifies a participant position within a match.
type Slot string

const (
	SlotA Slot = "A"
	SlotB Slot = "B"
)

// Outcome represents a match result from a player's perspective.
type Outcome string

const (
	OutcomeWin  Outcome = "win"
	OutcomeLoss Outcome = "loss"
	OutcomeDraw Outcome = "draw"
)

// RatingChange records an individual Elo rating mutation produced by a confirmed match.
type RatingChange struct {
	PlayerID     string
	OpponentID   string
	MatchID      string
	RatingBefore int
	RatingAfter  int
	Delta        int
	Outcome      Outcome
	RecordedAt   time.Time
}

// Match models a scheduled, reported, confirmed, or disputed fixture within a tournament.
type Match struct {
	ID             string
	TournamentID   string
	Group          string
	Round          int
	Position       int
	PlayerA        string
	PlayerB        string
	AllowDraws     bool
	IsBye          bool
	Status         MatchStatus
	ScoreA         int
	ScoreB         int
	WinnerID       string
	ReportedBy     string
	ReportedScoreA int
	ReportedScoreB int
	DisputedBy     string
	DisputedScoreA int
	DisputedScoreB int
	NextMatchID    string
	NextMatchSlot  Slot
}

// Standing represents one player's aggregated performance in a league or group table.
type Standing struct {
	PlayerID     string
	Group        string
	Played       int
	Wins         int
	Draws        int
	Losses       int
	ScoreFor     int
	ScoreAgainst int
	ScoreDiff    int
	Points       int
}

// PointsConfig defines points awarded for wins, draws, and losses in league tables.
type PointsConfig struct {
	Win  int
	Draw int
	Loss int
}
