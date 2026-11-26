package domain

import (
	"math"
	"strings"
	"time"
)

const (
	// DefaultRating is the starting Elo rating assigned to new players.
	DefaultRating = 1200
	// DefaultKFactor is the standard K-factor controlling rating sensitivity per match.
	DefaultKFactor = 32.0
)

// ExpectedScore returns the expected score (win probability) of player A against player B.
func ExpectedScore(ratingA, ratingB int) float64 {
	return 1.0 / (1.0 + math.Pow(10, float64(ratingB-ratingA)/400.0))
}

// OutcomeFromScore converts numeric match scores into player A's Outcome.
func OutcomeFromScore(scoreA, scoreB int) Outcome {
	switch {
	case scoreA > scoreB:
		return OutcomeWin
	case scoreA < scoreB:
		return OutcomeLoss
	default:
		return OutcomeDraw
	}
}

// CalculateElo computes zero-sum Elo rating deltas and history entries for both players in a match.
func CalculateElo(
	matchID, playerAID, playerBID string,
	ratingA, ratingB int,
	outcomeA Outcome,
	kFactor float64,
	now time.Time,
) (RatingChange, RatingChange, error) {
	if strings.TrimSpace(playerAID) == "" || strings.TrimSpace(playerBID) == "" {
		return RatingChange{}, RatingChange{}, ErrInvalidPlayerID
	}
	if playerAID == playerBID {
		return RatingChange{}, RatingChange{}, ErrSamePlayer
	}
	if math.IsNaN(kFactor) || math.IsInf(kFactor, 0) || kFactor <= 0 {
		return RatingChange{}, RatingChange{}, ErrInvalidKFactor
	}

	actualA, outcomeB, ok := outcomePair(outcomeA)
	if !ok {
		return RatingChange{}, RatingChange{}, ErrInvalidOutcome
	}

	expectedA := ExpectedScore(ratingA, ratingB)
	deltaA := int(math.Round(kFactor * (actualA - expectedA)))
	deltaB := -deltaA

	changeA := RatingChange{
		PlayerID:     playerAID,
		OpponentID:   playerBID,
		MatchID:      matchID,
		RatingBefore: ratingA,
		RatingAfter:  ratingA + deltaA,
		Delta:        deltaA,
		Outcome:      outcomeA,
		RecordedAt:   now,
	}
	changeB := RatingChange{
		PlayerID:     playerBID,
		OpponentID:   playerAID,
		MatchID:      matchID,
		RatingBefore: ratingB,
		RatingAfter:  ratingB + deltaB,
		Delta:        deltaB,
		Outcome:      outcomeB,
		RecordedAt:   now,
	}

	return changeA, changeB, nil
}

func outcomePair(outcomeA Outcome) (actualA float64, outcomeB Outcome, ok bool) {
	switch outcomeA {
	case OutcomeWin:
		return 1.0, OutcomeLoss, true
	case OutcomeLoss:
		return 0.0, OutcomeWin, true
	case OutcomeDraw:
		return 0.5, OutcomeDraw, true
	default:
		return 0, "", false
	}
}
