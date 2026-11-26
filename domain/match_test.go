package domain

import (
	"errors"
	"testing"
)

func newReadyMatch(allowDraws bool) *Match {
	return &Match{
		ID:           "t1-r1-m1",
		TournamentID: "t1",
		Round:        1,
		Position:     1,
		PlayerA:      "alice",
		PlayerB:      "bob",
		AllowDraws:   allowDraws,
		Status:       StatusScheduled,
	}
}

func TestReportResultTransitions(t *testing.T) {
	t.Run("scheduled to reported by player A", func(t *testing.T) {
		m := newReadyMatch(false)
		if err := ReportResult(m, "alice", 2, 1); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if m.Status != StatusReported {
			t.Fatalf("Status = %q, want %q", m.Status, StatusReported)
		}
		if m.ReportedBy != "alice" || m.ReportedScoreA != 2 || m.ReportedScoreB != 1 {
			t.Fatalf("unexpected reported fields: %+v", m)
		}
		if m.WinnerID != "" {
			t.Fatalf("WinnerID should remain empty before confirmation, got %q", m.WinnerID)
		}
	})

	t.Run("scheduled to reported by player B", func(t *testing.T) {
		m := newReadyMatch(false)
		if err := ReportResult(m, "bob", 0, 2); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if m.Status != StatusReported {
			t.Fatalf("Status = %q, want %q", m.Status, StatusReported)
		}
		if m.ReportedBy != "bob" || m.ReportedScoreA != 0 || m.ReportedScoreB != 2 {
			t.Fatalf("unexpected reported fields: %+v", m)
		}
	})

	confirmationTests := []struct {
		name       string
		allowDraws bool
		firstBy    string
		secondBy   string
		scoreA     int
		scoreB     int
		wantWinner string
	}{
		{
			name:       "player A wins after mutual confirmation",
			allowDraws: false,
			firstBy:    "alice",
			secondBy:   "bob",
			scoreA:     2,
			scoreB:     1,
			wantWinner: "alice",
		},
		{
			name:       "player B wins after mutual confirmation",
			allowDraws: false,
			firstBy:    "bob",
			secondBy:   "alice",
			scoreA:     1,
			scoreB:     3,
			wantWinner: "bob",
		},
		{
			name:       "draw confirmed when AllowDraws is true",
			allowDraws: true,
			firstBy:    "alice",
			secondBy:   "bob",
			scoreA:     2,
			scoreB:     2,
			wantWinner: "",
		},
	}

	for _, tt := range confirmationTests {
		t.Run(tt.name, func(t *testing.T) {
			m := newReadyMatch(tt.allowDraws)
			if err := ReportResult(m, tt.firstBy, tt.scoreA, tt.scoreB); err != nil {
				t.Fatalf("first report failed: %v", err)
			}
			if err := ReportResult(m, tt.secondBy, tt.scoreA, tt.scoreB); err != nil {
				t.Fatalf("second report failed: %v", err)
			}
			if m.Status != StatusConfirmed {
				t.Fatalf("Status = %q, want %q", m.Status, StatusConfirmed)
			}
			if m.ScoreA != tt.scoreA || m.ScoreB != tt.scoreB {
				t.Fatalf("final scores = %d-%d, want %d-%d", m.ScoreA, m.ScoreB, tt.scoreA, tt.scoreB)
			}
			if m.WinnerID != tt.wantWinner {
				t.Fatalf("WinnerID = %q, want %q", m.WinnerID, tt.wantWinner)
			}
		})
	}

	t.Run("reported to disputed on conflicting opponent score", func(t *testing.T) {
		m := newReadyMatch(false)
		if err := ReportResult(m, "alice", 2, 1); err != nil {
			t.Fatalf("first report failed: %v", err)
		}
		if err := ReportResult(m, "bob", 1, 2); err != nil {
			t.Fatalf("conflicting report failed: %v", err)
		}
		if m.Status != StatusDisputed {
			t.Fatalf("Status = %q, want %q", m.Status, StatusDisputed)
		}
		if m.DisputedBy != "bob" || m.DisputedScoreA != 1 || m.DisputedScoreB != 2 {
			t.Fatalf("unexpected dispute fields: %+v", m)
		}
		if m.WinnerID != "" {
			t.Fatalf("WinnerID should remain empty on dispute, got %q", m.WinnerID)
		}
	})
}

func TestResolveDispute(t *testing.T) {
	t.Run("disputed to confirmed with winner", func(t *testing.T) {
		m := newReadyMatch(false)
		_ = ReportResult(m, "alice", 2, 0)
		_ = ReportResult(m, "bob", 0, 2)

		if err := ResolveDispute(m, 2, 1); err != nil {
			t.Fatalf("ResolveDispute failed: %v", err)
		}
		if m.Status != StatusConfirmed {
			t.Fatalf("Status = %q, want %q", m.Status, StatusConfirmed)
		}
		if m.ScoreA != 2 || m.ScoreB != 1 || m.WinnerID != "alice" {
			t.Fatalf("unexpected resolved match: %+v", m)
		}
	})

	t.Run("disputed to confirmed as draw when allowed", func(t *testing.T) {
		m := newReadyMatch(true)
		_ = ReportResult(m, "alice", 2, 1)
		_ = ReportResult(m, "bob", 1, 2)

		if err := ResolveDispute(m, 1, 1); err != nil {
			t.Fatalf("ResolveDispute draw failed: %v", err)
		}
		if m.Status != StatusConfirmed || m.ScoreA != 1 || m.ScoreB != 1 || m.WinnerID != "" {
			t.Fatalf("unexpected resolved draw match: %+v", m)
		}
	})
}

func TestReportResultErrors(t *testing.T) {
	tests := []struct {
		name     string
		setup    func() *Match
		reporter string
		scoreA   int
		scoreB   int
		wantErr  error
	}{
		{
			name:     "nil match",
			setup:    func() *Match { return nil },
			reporter: "alice",
			scoreA:   1,
			scoreB:   0,
			wantErr:  ErrNilMatch,
		},
		{
			name: "bye match",
			setup: func() *Match {
				m := newReadyMatch(false)
				m.IsBye = true
				m.PlayerB = ""
				return m
			},
			reporter: "alice",
			scoreA:   1,
			scoreB:   0,
			wantErr:  ErrByeMatch,
		},
		{
			name: "match missing player B",
			setup: func() *Match {
				m := newReadyMatch(false)
				m.PlayerB = ""
				return m
			},
			reporter: "alice",
			scoreA:   1,
			scoreB:   0,
			wantErr:  ErrMatchNotReady,
		},
		{
			name:     "non-participant reporter",
			setup:    func() *Match { return newReadyMatch(false) },
			reporter: "charlie",
			scoreA:   2,
			scoreB:   0,
			wantErr:  ErrNotParticipant,
		},
		{
			name:     "negative score A",
			setup:    func() *Match { return newReadyMatch(false) },
			reporter: "alice",
			scoreA:   -1,
			scoreB:   2,
			wantErr:  ErrInvalidScore,
		},
		{
			name:     "negative score B",
			setup:    func() *Match { return newReadyMatch(false) },
			reporter: "alice",
			scoreA:   2,
			scoreB:   -1,
			wantErr:  ErrInvalidScore,
		},
		{
			name:     "draw rejected when AllowDraws is false",
			setup:    func() *Match { return newReadyMatch(false) },
			reporter: "alice",
			scoreA:   1,
			scoreB:   1,
			wantErr:  ErrDrawNotAllowed,
		},
		{
			name: "same player attempts self-confirmation",
			setup: func() *Match {
				m := newReadyMatch(false)
				_ = ReportResult(m, "alice", 2, 1)
				return m
			},
			reporter: "alice",
			scoreA:   2,
			scoreB:   1,
			wantErr:  ErrAlreadyReported,
		},
		{
			name: "report on already confirmed match",
			setup: func() *Match {
				m := newReadyMatch(false)
				_ = ReportResult(m, "alice", 2, 1)
				_ = ReportResult(m, "bob", 2, 1)
				return m
			},
			reporter: "alice",
			scoreA:   2,
			scoreB:   1,
			wantErr:  ErrMatchAlreadyConfirmed,
		},
		{
			name: "report on disputed match",
			setup: func() *Match {
				m := newReadyMatch(false)
				_ = ReportResult(m, "alice", 2, 1)
				_ = ReportResult(m, "bob", 1, 2)
				return m
			},
			reporter: "alice",
			scoreA:   2,
			scoreB:   1,
			wantErr:  ErrMatchDisputed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ReportResult(tt.setup(), tt.reporter, tt.scoreA, tt.scoreB)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ReportResult error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestResolveDisputeErrors(t *testing.T) {
	tests := []struct {
		name    string
		setup   func() *Match
		scoreA  int
		scoreB  int
		wantErr error
	}{
		{
			name:    "nil match",
			setup:   func() *Match { return nil },
			scoreA:  2,
			scoreB:  1,
			wantErr: ErrNilMatch,
		},
		{
			name: "reject scheduled match",
			setup: func() *Match {
				return newReadyMatch(false)
			},
			scoreA:  2,
			scoreB:  1,
			wantErr: ErrInvalidTransition,
		},
		{
			name: "reject reported match",
			setup: func() *Match {
				m := newReadyMatch(false)
				_ = ReportResult(m, "alice", 2, 1)
				return m
			},
			scoreA:  2,
			scoreB:  1,
			wantErr: ErrInvalidTransition,
		},
		{
			name: "reject confirmed match",
			setup: func() *Match {
				m := newReadyMatch(false)
				_ = ReportResult(m, "alice", 2, 1)
				_ = ReportResult(m, "bob", 2, 1)
				return m
			},
			scoreA:  2,
			scoreB:  1,
			wantErr: ErrInvalidTransition,
		},
		{
			name: "reject negative score",
			setup: func() *Match {
				m := newReadyMatch(false)
				_ = ReportResult(m, "alice", 2, 1)
				_ = ReportResult(m, "bob", 1, 2)
				return m
			},
			scoreA:  -1,
			scoreB:  1,
			wantErr: ErrInvalidScore,
		},
		{
			name: "reject draw when disallowed",
			setup: func() *Match {
				m := newReadyMatch(false)
				_ = ReportResult(m, "alice", 2, 1)
				_ = ReportResult(m, "bob", 1, 2)
				return m
			},
			scoreA:  1,
			scoreB:  1,
			wantErr: ErrDrawNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ResolveDispute(tt.setup(), tt.scoreA, tt.scoreB)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ResolveDispute error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
