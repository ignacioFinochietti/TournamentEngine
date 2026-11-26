package domain

import (
	"errors"
	"math"
	"testing"
	"time"
)

func TestExpectedScore(t *testing.T) {
	t.Run("equal ratings yield 0.5", func(t *testing.T) {
		got := ExpectedScore(1200, 1200)
		if math.Abs(got-0.5) > 1e-9 {
			t.Fatalf("ExpectedScore(1200, 1200) = %v, want 0.5", got)
		}
	})

	t.Run("complementary ratings sum to 1", func(t *testing.T) {
		a := ExpectedScore(1000, 1400)
		b := ExpectedScore(1400, 1000)
		if math.Abs((a+b)-1.0) > 1e-9 {
			t.Fatalf("ExpectedScore sum = %v, want 1.0", a+b)
		}
	})
}

func TestOutcomeFromScore(t *testing.T) {
	tests := []struct {
		name   string
		scoreA int
		scoreB int
		want   Outcome
	}{
		{name: "player A wins", scoreA: 2, scoreB: 1, want: OutcomeWin},
		{name: "player B wins", scoreA: 1, scoreB: 2, want: OutcomeLoss},
		{name: "draw match", scoreA: 1, scoreB: 1, want: OutcomeDraw},
		{name: "scoreless draw", scoreA: 0, scoreB: 0, want: OutcomeDraw},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := OutcomeFromScore(tt.scoreA, tt.scoreB); got != tt.want {
				t.Fatalf("OutcomeFromScore(%d, %d) = %q, want %q", tt.scoreA, tt.scoreB, got, tt.want)
			}
		})
	}
}

func TestCalculateElo(t *testing.T) {
	now := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		ratingA    int
		ratingB    int
		outcomeA   Outcome
		kFactor    float64
		wantDeltaA int
		wantDeltaB int
		wantOutB   Outcome
	}{
		{
			name:       "equal ratings player A wins",
			ratingA:    1200,
			ratingB:    1200,
			outcomeA:   OutcomeWin,
			kFactor:    DefaultKFactor,
			wantDeltaA: 16,
			wantDeltaB: -16,
			wantOutB:   OutcomeLoss,
		},
		{
			name:       "equal ratings player B wins",
			ratingA:    1200,
			ratingB:    1200,
			outcomeA:   OutcomeLoss,
			kFactor:    DefaultKFactor,
			wantDeltaA: -16,
			wantDeltaB: 16,
			wantOutB:   OutcomeWin,
		},
		{
			name:       "equal ratings draw",
			ratingA:    1200,
			ratingB:    1200,
			outcomeA:   OutcomeDraw,
			kFactor:    DefaultKFactor,
			wantDeltaA: 0,
			wantDeltaB: 0,
			wantOutB:   OutcomeDraw,
		},
		{
			name:       "upset underdog beats favorite",
			ratingA:    1000,
			ratingB:    1400,
			outcomeA:   OutcomeWin,
			kFactor:    DefaultKFactor,
			wantDeltaA: 29,
			wantDeltaB: -29,
			wantOutB:   OutcomeLoss,
		},
		{
			name:       "favorite beats underdog",
			ratingA:    1400,
			ratingB:    1000,
			outcomeA:   OutcomeWin,
			kFactor:    DefaultKFactor,
			wantDeltaA: 3,
			wantDeltaB: -3,
			wantOutB:   OutcomeLoss,
		},
		{
			name:       "underdog draws favorite",
			ratingA:    1000,
			ratingB:    1400,
			outcomeA:   OutcomeDraw,
			kFactor:    DefaultKFactor,
			wantDeltaA: 13,
			wantDeltaB: -13,
			wantOutB:   OutcomeDraw,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			changeA, changeB, err := CalculateElo(
				"m-1",
				"alice",
				"bob",
				tt.ratingA,
				tt.ratingB,
				tt.outcomeA,
				tt.kFactor,
				now,
			)
			if err != nil {
				t.Fatalf("CalculateElo returned unexpected error: %v", err)
			}

			if changeA.Delta != tt.wantDeltaA {
				t.Errorf("changeA.Delta = %d, want %d", changeA.Delta, tt.wantDeltaA)
			}
			if changeB.Delta != tt.wantDeltaB {
				t.Errorf("changeB.Delta = %d, want %d", changeB.Delta, tt.wantDeltaB)
			}
			if changeA.RatingAfter != tt.ratingA+tt.wantDeltaA {
				t.Errorf("changeA.RatingAfter = %d, want %d", changeA.RatingAfter, tt.ratingA+tt.wantDeltaA)
			}
			if changeB.RatingAfter != tt.ratingB+tt.wantDeltaB {
				t.Errorf("changeB.RatingAfter = %d, want %d", changeB.RatingAfter, tt.ratingB+tt.wantDeltaB)
			}
			if changeA.PlayerID != "alice" || changeA.OpponentID != "bob" {
				t.Errorf("unexpected player/opponent IDs on changeA: %+v", changeA)
			}
			if changeB.PlayerID != "bob" || changeB.OpponentID != "alice" {
				t.Errorf("unexpected player/opponent IDs on changeB: %+v", changeB)
			}
			if changeA.Outcome != tt.outcomeA || changeB.Outcome != tt.wantOutB {
				t.Errorf("unexpected outcomes: A=%q, B=%q", changeA.Outcome, changeB.Outcome)
			}
			if changeA.MatchID != "m-1" || changeB.MatchID != "m-1" {
				t.Errorf("MatchID not preserved: A=%q, B=%q", changeA.MatchID, changeB.MatchID)
			}
			if !changeA.RecordedAt.Equal(now) || !changeB.RecordedAt.Equal(now) {
				t.Errorf("RecordedAt not preserved: A=%v, B=%v", changeA.RecordedAt, changeB.RecordedAt)
			}
		})
	}
}

func TestCalculateEloZeroSumInvariant(t *testing.T) {
	now := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	pairs := []struct {
		rA int
		rB int
		k  float64
	}{
		{1200, 1200, 32},
		{1550, 1180, 32},
		{800, 2100, 40},
		{1347, 1348, 16},
	}
	outcomes := []Outcome{OutcomeWin, OutcomeLoss, OutcomeDraw}

	for _, p := range pairs {
		for _, out := range outcomes {
			cA, cB, err := CalculateElo("m-inv", "p1", "p2", p.rA, p.rB, out, p.k, now)
			if err != nil {
				t.Fatalf("CalculateElo(%d, %d, %s) unexpected err: %v", p.rA, p.rB, out, err)
			}
			if cA.Delta+cB.Delta != 0 {
				t.Fatalf("zero-sum violated for (%d, %d, %s): deltaA=%d, deltaB=%d", p.rA, p.rB, out, cA.Delta, cB.Delta)
			}
			if cA.RatingAfter != cA.RatingBefore+cA.Delta || cB.RatingAfter != cB.RatingBefore+cB.Delta {
				t.Fatalf("rating arithmetic mismatch: A=%+v B=%+v", cA, cB)
			}
		}
	}
}

func TestCalculateEloErrors(t *testing.T) {
	now := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		playerAID string
		playerBID string
		outcome   Outcome
		kFactor   float64
		wantErr   error
	}{
		{
			name:      "zero k-factor",
			playerAID: "alice",
			playerBID: "bob",
			outcome:   OutcomeWin,
			kFactor:   0,
			wantErr:   ErrInvalidKFactor,
		},
		{
			name:      "negative k-factor",
			playerAID: "alice",
			playerBID: "bob",
			outcome:   OutcomeWin,
			kFactor:   -16,
			wantErr:   ErrInvalidKFactor,
		},
		{
			name:      "NaN k-factor",
			playerAID: "alice",
			playerBID: "bob",
			outcome:   OutcomeWin,
			kFactor:   math.NaN(),
			wantErr:   ErrInvalidKFactor,
		},
		{
			name:      "invalid outcome",
			playerAID: "alice",
			playerBID: "bob",
			outcome:   Outcome("tie"),
			kFactor:   DefaultKFactor,
			wantErr:   ErrInvalidOutcome,
		},
		{
			name:      "empty player A",
			playerAID: "",
			playerBID: "bob",
			outcome:   OutcomeWin,
			kFactor:   DefaultKFactor,
			wantErr:   ErrInvalidPlayerID,
		},
		{
			name:      "whitespace player B",
			playerAID: "alice",
			playerBID: "   ",
			outcome:   OutcomeWin,
			kFactor:   DefaultKFactor,
			wantErr:   ErrInvalidPlayerID,
		},
		{
			name:      "same player",
			playerAID: "alice",
			playerBID: "alice",
			outcome:   OutcomeWin,
			kFactor:   DefaultKFactor,
			wantErr:   ErrSamePlayer,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := CalculateElo("m-err", tt.playerAID, tt.playerBID, 1200, 1200, tt.outcome, tt.kFactor, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("CalculateElo error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
