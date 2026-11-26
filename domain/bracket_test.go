package domain

import (
	"errors"
	"fmt"
	"math"
	"testing"
)

func makePlayers(n int) []string {
	players := make([]string, n)
	for i := range n {
		players[i] = fmt.Sprintf("p%d", i+1)
	}
	return players
}

func nextPow2ForTest(n int) int {
	p := 1
	for p < n {
		p *= 2
	}
	return p
}

func TestGenerateSingleElimination(t *testing.T) {
	sizes := []int{2, 3, 4, 5, 6, 7, 8, 9, 16}

	for _, n := range sizes {
		t.Run(fmt.Sprintf("%d_players", n), func(t *testing.T) {
			players := makePlayers(n)
			matches, err := GenerateSingleElimination("tour-1", players)
			if err != nil {
				t.Fatalf("GenerateSingleElimination(%d) unexpected error: %v", n, err)
			}

			bracketSize := nextPow2ForTest(n)
			wantTotal := bracketSize - 1
			wantRounds := int(math.Log2(float64(bracketSize)))
			wantByes := bracketSize - n

			if len(matches) != wantTotal {
				t.Fatalf("len(matches) = %d, want %d", len(matches), wantTotal)
			}

			byID := make(map[string]Match, len(matches))
			maxRound := 0
			r1Byes := 0
			byeWinners := make(map[string]bool)
			finals := 0

			for _, m := range matches {
				byID[m.ID] = m
				if m.Round > maxRound {
					maxRound = m.Round
				}
				if m.AllowDraws {
					t.Errorf("match %s has AllowDraws=true in single elimination", m.ID)
				}
				if m.NextMatchID == "" {
					finals++
					if m.Round != wantRounds {
						t.Errorf("final match %s in round %d, want round %d", m.ID, m.Round, wantRounds)
					}
				}
				if m.IsBye {
					if m.Round != 1 {
						t.Errorf("bye match %s in round %d, want round 1", m.ID, m.Round)
					}
					if m.PlayerA == "" && m.PlayerB == "" {
						t.Fatalf("bye-vs-bye match detected: %+v", m)
					}
					if m.PlayerA == "" || m.PlayerB != "" {
						t.Errorf("bye match %s should have real player in PlayerA and empty PlayerB: %+v", m.ID, m)
					}
					if m.Status != StatusConfirmed || m.WinnerID != m.PlayerA {
						t.Errorf("bye match %s not auto-confirmed for PlayerA: %+v", m.ID, m)
					}
					r1Byes++
					byeWinners[m.WinnerID] = true
				}
			}

			if maxRound != wantRounds {
				t.Errorf("maxRound = %d, want %d", maxRound, wantRounds)
			}
			if finals != 1 {
				t.Errorf("final match count = %d, want 1", finals)
			}
			if r1Byes != wantByes {
				t.Errorf("round 1 byes = %d, want %d", r1Byes, wantByes)
			}

			// Top seeds must receive the byes.
			for i := range wantByes {
				seed := players[i]
				if !byeWinners[seed] {
					t.Errorf("expected top seed %s to receive a bye", seed)
				}
			}

			// Verify bracket links and immediate bye promotion.
			for _, m := range matches {
				if m.NextMatchID == "" {
					continue
				}
				next, ok := byID[m.NextMatchID]
				if !ok {
					t.Fatalf("match %s points to missing NextMatchID %q", m.ID, m.NextMatchID)
				}
				if next.Round != m.Round+1 {
					t.Errorf("match %s (R%d) links to %s (R%d)", m.ID, m.Round, next.ID, next.Round)
				}
				if m.IsBye {
					switch m.NextMatchSlot {
					case SlotA:
						if next.PlayerA != m.WinnerID {
							t.Errorf("bye winner %s not promoted to %s.PlayerA (got %q)", m.WinnerID, next.ID, next.PlayerA)
						}
					case SlotB:
						if next.PlayerB != m.WinnerID {
							t.Errorf("bye winner %s not promoted to %s.PlayerB (got %q)", m.WinnerID, next.ID, next.PlayerB)
						}
					default:
						t.Errorf("bye match %s has invalid NextMatchSlot %q", m.ID, m.NextMatchSlot)
					}
				}
			}
		})
	}

	t.Run("5 players populates R2 match fed by two R1 byes", func(t *testing.T) {
		matches, err := GenerateSingleElimination("tour-5", makePlayers(5))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		readyR2 := 0
		for _, m := range matches {
			if m.Round == 2 && m.PlayerA != "" && m.PlayerB != "" && m.Status == StatusScheduled {
				readyR2++
			}
		}
		if readyR2 != 1 {
			t.Fatalf("ready R2 matches = %d, want 1 (fed by two R1 byes)", readyR2)
		}
	})
}

func TestGenerateSingleEliminationErrors(t *testing.T) {
	tests := []struct {
		name    string
		tourID  string
		players []string
		wantErr error
	}{
		{name: "empty tournament id", tourID: "", players: []string{"p1", "p2"}, wantErr: ErrInvalidTournamentID},
		{name: "whitespace tournament id", tourID: "   ", players: []string{"p1", "p2"}, wantErr: ErrInvalidTournamentID},
		{name: "zero players", tourID: "t1", players: nil, wantErr: ErrInsufficientPlayers},
		{name: "single player", tourID: "t1", players: []string{"p1"}, wantErr: ErrInsufficientPlayers},
		{name: "empty player id", tourID: "t1", players: []string{"p1", ""}, wantErr: ErrInvalidPlayerID},
		{name: "duplicate player id", tourID: "t1", players: []string{"p1", "p2", "p1"}, wantErr: ErrDuplicatePlayer},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := GenerateSingleElimination(tt.tourID, tt.players)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestAdvanceWinner(t *testing.T) {
	t.Run("full 5-player bracket simulation produces champion", func(t *testing.T) {
		matches, err := GenerateSingleElimination("cup-5", makePlayers(5))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		var finalWinner string
		for round := 1; round <= 3; round++ {
			for i := range matches {
				m := &matches[i]
				if m.Round != round || m.IsBye {
					continue
				}
				if m.PlayerA == "" || m.PlayerB == "" {
					t.Fatalf("round %d match %s missing players: %+v", round, m.ID, *m)
				}

				if err := ReportResult(m, m.PlayerA, 2, 0); err != nil {
					t.Fatalf("first report on %s failed: %v", m.ID, err)
				}
				if err := ReportResult(m, m.PlayerB, 2, 0); err != nil {
					t.Fatalf("confirm report on %s failed: %v", m.ID, err)
				}

				next, err := AdvanceWinner(matches, m.ID)
				if err != nil {
					t.Fatalf("AdvanceWinner(%s) failed: %v", m.ID, err)
				}
				if round < 3 && next == nil {
					t.Fatalf("non-final match %s returned nil next match", m.ID)
				}
				if round == 3 {
					if next != nil {
						t.Fatalf("final match %s returned non-nil next match %+v", m.ID, next)
					}
					finalWinner = m.WinnerID
				}
			}
		}

		if finalWinner != "p1" {
			t.Fatalf("champion = %q, want %q (top seed winning each match)", finalWinner, "p1")
		}
	})

	t.Run("disputed match resolved then promoted and idempotent", func(t *testing.T) {
		matches, err := GenerateSingleElimination("cup-4", makePlayers(4))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		m := &matches[0]
		_ = ReportResult(m, m.PlayerA, 2, 1)
		_ = ReportResult(m, m.PlayerB, 1, 2)
		if err := ResolveDispute(m, 1, 2); err != nil {
			t.Fatalf("ResolveDispute failed: %v", err)
		}

		next, err := AdvanceWinner(matches, m.ID)
		if err != nil {
			t.Fatalf("AdvanceWinner failed: %v", err)
		}
		if next == nil || next.PlayerA != m.PlayerB {
			t.Fatalf("expected %s in next.PlayerA, got %+v", m.PlayerB, next)
		}

		// Calling AdvanceWinner again on the same confirmed match is idempotent.
		nextAgain, err := AdvanceWinner(matches, m.ID)
		if err != nil || nextAgain.PlayerA != m.PlayerB {
			t.Fatalf("idempotent AdvanceWinner failed: next=%+v err=%v", nextAgain, err)
		}
	})

	t.Run("error cases", func(t *testing.T) {
		matches, _ := GenerateSingleElimination("cup-4", makePlayers(4))

		if _, err := AdvanceWinner(matches, "does-not-exist"); !errors.Is(err, ErrMatchNotFound) {
			t.Errorf("unknown match error = %v, want ErrMatchNotFound", err)
		}
		if _, err := AdvanceWinner(matches, matches[0].ID); !errors.Is(err, ErrMatchNotConfirmed) {
			t.Errorf("unconfirmed match error = %v, want ErrMatchNotConfirmed", err)
		}

		// Confirmed match missing WinnerID.
		noWinner := []Match{{
			ID:          "m1",
			Status:      StatusConfirmed,
			NextMatchID: "m2",
		}}
		if _, err := AdvanceWinner(noWinner, "m1"); !errors.Is(err, ErrNoWinner) {
			t.Errorf("empty winner error = %v, want ErrNoWinner", err)
		}

		// Slot conflict on destination match.
		conflict := []Match{
			{
				ID:            "m1",
				Status:        StatusConfirmed,
				WinnerID:      "p1",
				NextMatchID:   "m2",
				NextMatchSlot: SlotA,
			},
			{
				ID:      "m2",
				PlayerA: "p3",
				Status:  StatusScheduled,
			},
		}
		if _, err := AdvanceWinner(conflict, "m1"); !errors.Is(err, ErrSlotConflict) {
			t.Errorf("slot conflict error = %v, want ErrSlotConflict", err)
		}
	})
}

func TestGenerateLeague(t *testing.T) {
	sizes := []int{2, 3, 4, 5, 6}

	for _, n := range sizes {
		t.Run(fmt.Sprintf("%d_players", n), func(t *testing.T) {
			players := makePlayers(n)
			matches, err := GenerateLeague("lg-1", players)
			if err != nil {
				t.Fatalf("GenerateLeague(%d) unexpected error: %v", n, err)
			}

			wantTotal := n * (n - 1) / 2
			if len(matches) != wantTotal {
				t.Fatalf("len(matches) = %d, want %d", len(matches), wantTotal)
			}

			seenPairs := make(map[string]int)
			seenInRound := make(map[int]map[string]bool)

			for _, m := range matches {
				if !m.AllowDraws || m.IsBye || m.Status != StatusScheduled || m.NextMatchID != "" {
					t.Errorf("unexpected league match flags: %+v", m)
				}
				if m.PlayerA == "" || m.PlayerB == "" || m.PlayerA == m.PlayerB {
					t.Fatalf("invalid league pairing: %+v", m)
				}

				if seenInRound[m.Round] == nil {
					seenInRound[m.Round] = make(map[string]bool)
				}
				if seenInRound[m.Round][m.PlayerA] || seenInRound[m.Round][m.PlayerB] {
					t.Errorf("player scheduled twice in round %d: %+v", m.Round, m)
				}
				seenInRound[m.Round][m.PlayerA] = true
				seenInRound[m.Round][m.PlayerB] = true

				a, b := m.PlayerA, m.PlayerB
				if a > b {
					a, b = b, a
				}
				seenPairs[a+"|"+b]++
			}

			if len(seenPairs) != wantTotal {
				t.Fatalf("unique pairs = %d, want %d", len(seenPairs), wantTotal)
			}
			for pair, count := range seenPairs {
				if count != 1 {
					t.Errorf("pair %s appeared %d times, want 1", pair, count)
				}
			}
		})
	}

	t.Run("validation errors", func(t *testing.T) {
		if _, err := GenerateLeague("", []string{"p1", "p2"}); !errors.Is(err, ErrInvalidTournamentID) {
			t.Errorf("empty tournament id err = %v, want ErrInvalidTournamentID", err)
		}
		if _, err := GenerateLeague("lg", []string{"p1"}); !errors.Is(err, ErrInsufficientPlayers) {
			t.Errorf("1 player err = %v, want ErrInsufficientPlayers", err)
		}
		if _, err := GenerateLeague("lg", []string{"p1", "p1"}); !errors.Is(err, ErrDuplicatePlayer) {
			t.Errorf("duplicate player err = %v, want ErrDuplicatePlayer", err)
		}
	})
}

func TestGenerateGroups(t *testing.T) {
	t.Run("8 players into 2 snake-seeded groups", func(t *testing.T) {
		matches, err := GenerateGroups("grp-8", makePlayers(8), 2)
		if err != nil {
			t.Fatalf("GenerateGroups unexpected error: %v", err)
		}
		if len(matches) != 12 {
			t.Fatalf("len(matches) = %d, want 12", len(matches))
		}

		groupPlayers := map[string]map[string]bool{
			"A": {},
			"B": {},
		}
		for _, m := range matches {
			if m.Group != "A" && m.Group != "B" {
				t.Fatalf("unexpected group %q on match %s", m.Group, m.ID)
			}
			groupPlayers[m.Group][m.PlayerA] = true
			groupPlayers[m.Group][m.PlayerB] = true
		}

		for _, p := range []string{"p1", "p4", "p5", "p8"} {
			if !groupPlayers["A"][p] {
				t.Errorf("expected %s in group A", p)
			}
		}
		for _, p := range []string{"p2", "p3", "p6", "p7"} {
			if !groupPlayers["B"][p] {
				t.Errorf("expected %s in group B", p)
			}
		}
	})

	t.Run("7 players into 2 groups produces 3 and 6 matches", func(t *testing.T) {
		matches, err := GenerateGroups("grp-7", makePlayers(7), 2)
		if err != nil {
			t.Fatalf("GenerateGroups unexpected error: %v", err)
		}
		if len(matches) != 9 {
			t.Fatalf("len(matches) = %d, want 9 (3 + 6)", len(matches))
		}
	})

	t.Run("validation errors", func(t *testing.T) {
		if _, err := GenerateGroups("grp", makePlayers(4), 0); !errors.Is(err, ErrInvalidGroupCount) {
			t.Errorf("zero groups err = %v, want ErrInvalidGroupCount", err)
		}
		if _, err := GenerateGroups("grp", makePlayers(5), 3); !errors.Is(err, ErrInvalidGroupCount) {
			t.Errorf("too many groups err = %v, want ErrInvalidGroupCount", err)
		}
	})
}

func TestLeagueStandings(t *testing.T) {
	players := []string{"alpha", "bravo", "charlie", "delta", "idle"}
	matches := []Match{
		{ID: "m1", PlayerA: "alpha", PlayerB: "bravo", Status: StatusConfirmed, ScoreA: 2, ScoreB: 0},
		{ID: "m2", PlayerA: "charlie", PlayerB: "delta", Status: StatusConfirmed, ScoreA: 3, ScoreB: 1},
		{ID: "m3", PlayerA: "alpha", PlayerB: "charlie", Status: StatusConfirmed, ScoreA: 1, ScoreB: 1},
		{ID: "m4", PlayerA: "bravo", PlayerB: "delta", Status: StatusConfirmed, ScoreA: 2, ScoreB: 2},
		// Non-confirmed and bye matches must be ignored.
		{ID: "m5", PlayerA: "idle", PlayerB: "delta", Status: StatusScheduled, ScoreA: 9, ScoreB: 0},
		{ID: "m6", PlayerA: "idle", PlayerB: "bravo", Status: StatusReported, ScoreA: 5, ScoreB: 0},
		{ID: "m7", PlayerA: "idle", PlayerB: "alpha", Status: StatusDisputed, ScoreA: 4, ScoreB: 0},
		{ID: "m8", PlayerA: "idle", PlayerB: "", IsBye: true, Status: StatusConfirmed, ScoreA: 1, ScoreB: 0},
	}

	got := LeagueStandings(players, matches, DefaultPointsConfig())
	if len(got) != 5 {
		t.Fatalf("len(standings) = %d, want 5", len(got))
	}

	// Standings check:
	// charlie: 4 pts (1W 1D, GF 4 GA 2, GD +2)
	// alpha:   4 pts (1W 1D, GF 3 GA 1, GD +2) -> tie on pts & GD, charlie ahead by GF (4 > 3)
	// bravo:   1 pt  (0W 1D 1L, GF 2 GA 4, GD -2)
	// delta:   1 pt  (0W 1D 1L, GF 3 GA 5, GD -2) -> tie on pts & GD, delta ahead by GF (3 > 2)
	// idle:    0 pts (0 played)
	wantOrder := []string{"charlie", "alpha", "delta", "bravo", "idle"}
	for i, wantID := range wantOrder {
		if got[i].PlayerID != wantID {
			t.Errorf("rank %d = %q, want %q (full=%+v)", i+1, got[i].PlayerID, wantID, got)
		}
	}

	if got[0].Points != 4 || got[0].Wins != 1 || got[0].Draws != 1 || got[0].ScoreDiff != 2 {
		t.Errorf("unexpected charlie stats: %+v", got[0])
	}
	if got[4].Played != 0 || got[4].Points != 0 {
		t.Errorf("unexpected idle stats: %+v", got[4])
	}
}
