package sqlite_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"tournament-engine/domain"
	"tournament-engine/internal/app"
	"tournament-engine/internal/storage/sqlite"
)

func openTestStore(t *testing.T) (*sqlite.Store, string) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	store, err := sqlite.Open(dbPath)
	if err != nil {
		t.Fatalf("sqlite.Open(%q) failed: %v", dbPath, err)
	}
	t.Cleanup(func() {
		_ = store.Close()
	})
	return store, dbPath
}

func TestOpenIdempotentAndPlayerCRUD(t *testing.T) {
	ctx := context.Background()
	store, dbPath := openTestStore(t)
	svc := app.NewService(store)

	p1, err := svc.CreatePlayer(ctx, app.CreatePlayerInput{Handle: "ana", Name: "Ana"})
	if err != nil {
		t.Fatalf("CreatePlayer failed: %v", err)
	}

	if _, err := svc.CreatePlayer(ctx, app.CreatePlayerInput{Handle: "ANA", Name: "Ana Dup"}); !errors.Is(err, app.ErrConflict) {
		t.Fatalf("duplicate handle error = %v, want app.ErrConflict", err)
	}

	if _, err := store.GetPlayerByID(ctx, "missing"); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("unknown player id err = %v, want ErrNotFound", err)
	}
	if _, err := store.GetPlayerByHandle(ctx, "nobody"); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("unknown handle err = %v, want ErrNotFound", err)
	}

	// Re-open the existing database file to verify schema idempotency and durability.
	if err := store.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	reopened, err := sqlite.Open(dbPath)
	if err != nil {
		t.Fatalf("re-open failed: %v", err)
	}
	defer func() { _ = reopened.Close() }()

	got, err := reopened.GetPlayerByID(ctx, p1.ID)
	if err != nil || got.Handle != "ana" || got.Elo != domain.DefaultRating {
		t.Fatalf("reopened GetPlayerByID = %+v, err=%v", got, err)
	}
}

func TestFivePlayerSingleEliminationEndToEnd(t *testing.T) {
	ctx := context.Background()
	store, _ := openTestStore(t)
	svc := app.NewService(store)

	playerIDs := make([]string, 5)
	for i := range 5 {
		p, err := svc.CreatePlayer(ctx, app.CreatePlayerInput{
			Handle:     fmt.Sprintf("seed%d", i+1),
			Name:       fmt.Sprintf("Seed %d", i+1),
			InitialElo: 1400 - i*50,
		})
		if err != nil {
			t.Fatalf("CreatePlayer %d failed: %v", i+1, err)
		}
		playerIDs[i] = p.ID
	}

	detail, err := svc.CreateTournament(ctx, app.CreateTournamentInput{
		Name:      "F5 Knockout",
		Sport:     "football5",
		Format:    domain.FormatSingleElimination,
		PlayerIDs: playerIDs,
		SeedByElo: true,
	})
	if err != nil {
		t.Fatalf("CreateTournament failed: %v", err)
	}
	if len(detail.Matches) != 7 {
		t.Fatalf("len(matches) = %d, want 7", len(detail.Matches))
	}

	// Verify R1 byes promoted immediately into R2.
	var r1Playable domain.Match
	for _, m := range detail.Matches {
		if m.Round == 1 && !m.IsBye {
			r1Playable = m
			break
		}
	}
	if r1Playable.ID == "" {
		t.Fatal("expected one playable round-1 match in 5-player bracket")
	}

	// Dispute R1 match first and verify zero Elo/bracket mutation.
	_, err = svc.ReportMatchResult(ctx, app.ReportMatchInput{
		TournamentID: detail.Tournament.ID,
		MatchID:      r1Playable.ID,
		ReporterID:   r1Playable.PlayerA,
		ScoreA:       3,
		ScoreB:       1,
	})
	if err != nil {
		t.Fatalf("R1 report 1 failed: %v", err)
	}
	disputed, err := svc.ReportMatchResult(ctx, app.ReportMatchInput{
		TournamentID: detail.Tournament.ID,
		MatchID:      r1Playable.ID,
		ReporterID:   r1Playable.PlayerB,
		ScoreA:       1,
		ScoreB:       3,
	})
	if err != nil {
		t.Fatalf("R1 conflicting report failed: %v", err)
	}
	if disputed.Match.Status != domain.StatusDisputed || len(disputed.RatingChanges) != 0 {
		t.Fatalf("unexpected dispute result: %+v", disputed)
	}
	historyBefore, _ := store.ListAllRatingHistory(ctx)
	if len(historyBefore) != 0 {
		t.Fatalf("expected 0 rating_history rows while disputed, got %d", len(historyBefore))
	}

	// Resolve dispute -> atomically confirms, promotes winner, and records 2 Elo history entries.
	resolved, err := svc.ResolveMatchDispute(ctx, app.ResolveDisputeInput{
		TournamentID: detail.Tournament.ID,
		MatchID:      r1Playable.ID,
		ScoreA:       3,
		ScoreB:       1,
	})
	if err != nil {
		t.Fatalf("ResolveMatchDispute failed: %v", err)
	}
	if resolved.Match.Status != domain.StatusConfirmed || resolved.AdvancedMatch == nil {
		t.Fatalf("unexpected resolved output: %+v", resolved)
	}
	if len(resolved.RatingChanges) != 2 {
		t.Fatalf("expected 2 rating changes, got %d", len(resolved.RatingChanges))
	}

	// Play remaining rounds (R2 and R3) via mutual confirmation.
	for round := 2; round <= 3; round++ {
		current, err := svc.GetTournamentDetail(ctx, detail.Tournament.ID)
		if err != nil {
			t.Fatalf("GetTournamentDetail round %d failed: %v", round, err)
		}
		for _, m := range current.Matches {
			if m.Round != round {
				continue
			}
			if _, err := svc.ReportMatchResult(ctx, app.ReportMatchInput{
				TournamentID: detail.Tournament.ID,
				MatchID:      m.ID,
				ReporterID:   m.PlayerA,
				ScoreA:       2,
				ScoreB:       0,
			}); err != nil {
				t.Fatalf("R%d %s report 1 failed: %v", round, m.ID, err)
			}
			out, err := svc.ReportMatchResult(ctx, app.ReportMatchInput{
				TournamentID: detail.Tournament.ID,
				MatchID:      m.ID,
				ReporterID:   m.PlayerB,
				ScoreA:       2,
				ScoreB:       0,
			})
			if err != nil {
				t.Fatalf("R%d %s report 2 failed: %v", round, m.ID, err)
			}
			if round == 3 && out.TournamentStatus != app.TournamentStatusCompleted {
				t.Fatalf("final status = %q, want completed", out.TournamentStatus)
			}
		}
	}

	finished, err := svc.GetTournamentDetail(ctx, detail.Tournament.ID)
	if err != nil {
		t.Fatalf("final GetTournamentDetail failed: %v", err)
	}
	if finished.Tournament.Status != app.TournamentStatusCompleted || finished.Tournament.WinnerID != playerIDs[0] {
		t.Fatalf("finished tournament = %+v, want completed winner %s", finished.Tournament, playerIDs[0])
	}
}

func TestThreePlayerLeagueLeaderboardAndProfile(t *testing.T) {
	ctx := context.Background()
	store, _ := openTestStore(t)
	svc := app.NewService(store)

	alice, _ := svc.CreatePlayer(ctx, app.CreatePlayerInput{Handle: "alice", Name: "Alice"})
	bob, _ := svc.CreatePlayer(ctx, app.CreatePlayerInput{Handle: "bob", Name: "Bob"})
	carol, _ := svc.CreatePlayer(ctx, app.CreatePlayerInput{Handle: "carol", Name: "Carol"})

	detail, err := svc.CreateTournament(ctx, app.CreateTournamentInput{
		Name:      "Padel Liga",
		Sport:     "padel",
		Format:    domain.FormatLeague,
		PlayerIDs: []string{alice.ID, bob.ID, carol.ID},
	})
	if err != nil {
		t.Fatalf("CreateTournament league failed: %v", err)
	}
	if len(detail.Matches) != 3 {
		t.Fatalf("len(matches) = %d, want 3", len(detail.Matches))
	}

	// Confirm all 3 matches (one draw, two decisive results favoring alice).
	for _, m := range detail.Matches {
		sA, sB := 1, 1
		if m.PlayerA == alice.ID {
			sA, sB = 2, 0
		} else if m.PlayerB == alice.ID {
			sA, sB = 0, 2
		}
		if _, err := svc.ReportMatchResult(ctx, app.ReportMatchInput{
			TournamentID: detail.Tournament.ID,
			MatchID:      m.ID,
			ReporterID:   m.PlayerA,
			ScoreA:       sA,
			ScoreB:       sB,
		}); err != nil {
			t.Fatalf("report 1 failed: %v", err)
		}
		if _, err := svc.ReportMatchResult(ctx, app.ReportMatchInput{
			TournamentID: detail.Tournament.ID,
			MatchID:      m.ID,
			ReporterID:   m.PlayerB,
			ScoreA:       sA,
			ScoreB:       sB,
		}); err != nil {
			t.Fatalf("report 2 failed: %v", err)
		}
	}

	finalDetail, err := svc.GetTournamentDetail(ctx, detail.Tournament.ID)
	if err != nil {
		t.Fatalf("GetTournamentDetail failed: %v", err)
	}
	if finalDetail.Tournament.Status != app.TournamentStatusCompleted || finalDetail.Tournament.WinnerID != alice.ID {
		t.Fatalf("expected completed league won by alice, got %+v", finalDetail.Tournament)
	}
	if len(finalDetail.Standings) != 3 || finalDetail.Standings[0].PlayerID != alice.ID || finalDetail.Standings[0].Points != 6 {
		t.Fatalf("unexpected league standings: %+v", finalDetail.Standings)
	}

	board, err := svc.GetLeaderboard(ctx)
	if err != nil || len(board) != 3 || board[0].Player.ID != alice.ID {
		t.Fatalf("unexpected leaderboard: %+v, err=%v", board, err)
	}

	profile, err := svc.GetPublicProfileByHandle(ctx, "alice")
	if err != nil {
		t.Fatalf("GetPublicProfileByHandle failed: %v", err)
	}
	if profile.Rank != 1 || profile.Stats.Wins != 2 || profile.Stats.Played != 2 || len(profile.RatingHistory) != 2 {
		t.Fatalf("unexpected alice profile: %+v", profile)
	}
	if profile.RatingHistory[0].ID < profile.RatingHistory[1].ID {
		t.Errorf("expected rating history newest-first, got IDs %d then %d", profile.RatingHistory[0].ID, profile.RatingHistory[1].ID)
	}
}

func TestAtomicTransactionRollbackOnAdvanceConflict(t *testing.T) {
	ctx := context.Background()
	store, dbPath := openTestStore(t)
	svc := app.NewService(store)

	ids := make([]string, 4)
	for i := range 4 {
		p, err := svc.CreatePlayer(ctx, app.CreatePlayerInput{
			Handle: fmt.Sprintf("rb%d", i+1),
			Name:   fmt.Sprintf("RB %d", i+1),
		})
		if err != nil {
			t.Fatalf("CreatePlayer failed: %v", err)
		}
		ids[i] = p.ID
	}

	detail, err := svc.CreateTournament(ctx, app.CreateTournamentInput{
		Name:      "Rollback Cup",
		Sport:     "gaming",
		Format:    domain.FormatSingleElimination,
		PlayerIDs: ids,
	})
	if err != nil {
		t.Fatalf("CreateTournament failed: %v", err)
	}

	m1 := detail.Matches[0]
	if _, err := svc.ReportMatchResult(ctx, app.ReportMatchInput{
		TournamentID: detail.Tournament.ID,
		MatchID:      m1.ID,
		ReporterID:   m1.PlayerA,
		ScoreA:       2,
		ScoreB:       0,
	}); err != nil {
		t.Fatalf("first report failed: %v", err)
	}

	// Close store momentarily and corrupt R2 destination slot directly in SQLite so
	// AdvanceWinner returns ErrSlotConflict after UpdateMatch(m1) already ran inside InTx.
	if err := store.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	rawDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("raw sql.Open failed: %v", err)
	}
	if _, err := rawDB.Exec(`UPDATE matches SET player_a = 'intruder' WHERE id = ?`, m1.NextMatchID); err != nil {
		_ = rawDB.Close()
		t.Fatalf("corrupt next match failed: %v", err)
	}
	_ = rawDB.Close()

	reopened, err := sqlite.Open(dbPath)
	if err != nil {
		t.Fatalf("reopen failed: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	svc2 := app.NewService(reopened)

	_, err = svc2.ReportMatchResult(ctx, app.ReportMatchInput{
		TournamentID: detail.Tournament.ID,
		MatchID:      m1.ID,
		ReporterID:   m1.PlayerB,
		ScoreA:       2,
		ScoreB:       0,
	})
	if !errors.Is(err, domain.ErrSlotConflict) {
		t.Fatalf("expected ErrSlotConflict, got %v", err)
	}

	// Verify full SQL transaction rollback: match still reported, Elos untouched, 0 history rows.
	persistedMatch, err := reopened.GetMatchByID(ctx, m1.ID)
	if err != nil {
		t.Fatalf("GetMatchByID failed: %v", err)
	}
	if persistedMatch.Status != domain.StatusReported {
		t.Fatalf("match status = %q after rollback, want reported", persistedMatch.Status)
	}
	pA, _ := reopened.GetPlayerByID(ctx, m1.PlayerA)
	pB, _ := reopened.GetPlayerByID(ctx, m1.PlayerB)
	if pA.Elo != domain.DefaultRating || pB.Elo != domain.DefaultRating {
		t.Fatalf("player Elos mutated on rollback: pA=%d pB=%d", pA.Elo, pB.Elo)
	}
	history, _ := reopened.ListAllRatingHistory(ctx)
	if len(history) != 0 {
		t.Fatalf("rating_history len = %d after rollback, want 0", len(history))
	}
}

func TestPerSportRatingsPersistenceAndRollback(t *testing.T) {
	ctx := context.Background()
	store, dbPath := openTestStore(t)
	svc := app.NewService(store)

	alice, _ := svc.CreatePlayer(ctx, app.CreatePlayerInput{Handle: "alice", Name: "Alice"})
	bob, _ := svc.CreatePlayer(ctx, app.CreatePlayerInput{Handle: "bob", Name: "Bob"})

	f5, err := svc.CreateTournament(ctx, app.CreateTournamentInput{
		Name:      "F5 Cup",
		Sport:     "Football 5",
		Format:    domain.FormatSingleElimination,
		PlayerIDs: []string{alice.ID, bob.ID},
	})
	if err != nil {
		t.Fatalf("CreateTournament f5 failed: %v", err)
	}
	m := f5.Matches[0]
	_, _ = svc.ReportMatchResult(ctx, app.ReportMatchInput{TournamentID: f5.Tournament.ID, MatchID: m.ID, ReporterID: m.PlayerA, ScoreA: 2, ScoreB: 0})
	_, _ = svc.ReportMatchResult(ctx, app.ReportMatchInput{TournamentID: f5.Tournament.ID, MatchID: m.ID, ReporterID: m.PlayerB, ScoreA: 2, ScoreB: 0})

	// Rollback check: fail a subsequent tournament mutation after updating sport rating.
	sentinelErr := errors.New("force sport rating rollback")
	_ = store.InTx(ctx, func(repo app.Repository) error {
		if err := repo.UpsertPlayerSportRating(ctx, app.SportRating{
			PlayerID: alice.ID,
			Sport:    "padel",
			Elo:      1450,
		}); err != nil {
			t.Fatalf("UpsertPlayerSportRating failed: %v", err)
		}
		return sentinelErr
	})

	if err := store.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	reopened, err := sqlite.Open(dbPath)
	if err != nil {
		t.Fatalf("reopen failed: %v", err)
	}
	defer func() { _ = reopened.Close() }()

	svc2 := app.NewService(reopened)
	f5Board, err := svc2.GetLeaderboardBySport(ctx, "football 5")
	if err != nil || len(f5Board) != 2 || f5Board[0].Player.ID != m.PlayerA {
		t.Fatalf("expected persisted football 5 leaderboard, got %+v, err=%v", f5Board, err)
	}
	padelRatings, err := reopened.ListSportRatingsBySport(ctx, "padel")
	if err != nil {
		t.Fatalf("ListSportRatingsBySport failed: %v", err)
	}
	if len(padelRatings) != 0 {
		t.Fatalf("expected rolled-back padel sport ratings, got %+v", padelRatings)
	}
}

func TestTeamTournamentSQLitePersistenceAndLegacyMigration(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "legacy.db")

	// Create a pre-T8 legacy database missing participant_type and update_member_elo on tournaments.
	legacyDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("sql.Open legacy failed: %v", err)
	}
	if _, err := legacyDB.Exec(`
		CREATE TABLE players (
			id TEXT PRIMARY KEY,
			handle TEXT NOT NULL UNIQUE,
			name TEXT NOT NULL,
			elo INTEGER NOT NULL,
			created_at TEXT NOT NULL
		);
		CREATE TABLE tournaments (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			sport TEXT NOT NULL,
			format TEXT NOT NULL,
			num_groups INTEGER NOT NULL DEFAULT 0,
			k_factor REAL NOT NULL,
			status TEXT NOT NULL,
			winner_id TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		);
		INSERT INTO players (id, handle, name, elo, created_at) VALUES ('p1', 'p1', 'Player One', 1320, '2026-11-26T00:00:00Z');
		INSERT INTO tournaments (id, name, sport, format, num_groups, k_factor, status, winner_id, created_at)
		VALUES ('legacy-t', 'Legacy Cup', 'Padel', 'league', 0, 32, 'active', '', '2026-11-26T00:00:00Z');
	`); err != nil {
		_ = legacyDB.Close()
		t.Fatalf("seed legacy schema failed: %v", err)
	}
	_ = legacyDB.Close()

	store, err := sqlite.Open(dbPath)
	if err != nil {
		t.Fatalf("sqlite.Open on legacy DB failed: %v", err)
	}
	svc := app.NewService(store)

	// Verify pre-existing legacy tournament still loads cleanly with ParticipantTypeIndividual default.
	legacyTourney, err := store.GetTournamentByID(ctx, "legacy-t")
	if err != nil || legacyTourney.ParticipantType != app.ParticipantTypeIndividual {
		_ = store.Close()
		t.Fatalf("legacy tournament scan = %+v, err=%v", legacyTourney, err)
	}

	p2, _ := svc.CreatePlayer(ctx, app.CreatePlayerInput{Handle: "p2", Name: "Player Two"})
	p3, _ := svc.CreatePlayer(ctx, app.CreatePlayerInput{Handle: "p3", Name: "Player Three"})
	p4, _ := svc.CreatePlayer(ctx, app.CreatePlayerInput{Handle: "p4", Name: "Player Four"})
	_ = store.UpsertPlayerSportRating(ctx, app.SportRating{PlayerID: "p1", Sport: "padel", Elo: 1320})
	_ = store.UpsertPlayerSportRating(ctx, app.SportRating{PlayerID: p3.ID, Sport: "padel", Elo: 1120})

	team1, err := svc.CreateTeam(ctx, app.CreateTeamInput{Name: "Alpha", MemberIDs: []string{"p1", p2.ID}})
	if err != nil {
		_ = store.Close()
		t.Fatalf("CreateTeam alpha failed: %v", err)
	}
	team2, err := svc.CreateTeam(ctx, app.CreateTeamInput{Name: "Beta", MemberIDs: []string{p3.ID, p4.ID}})
	if err != nil {
		_ = store.Close()
		t.Fatalf("CreateTeam beta failed: %v", err)
	}

	detail, err := svc.CreateTournament(ctx, app.CreateTournamentInput{
		Name:      "Doubles Cup",
		Sport:     "Padel",
		Format:    domain.FormatSingleElimination,
		TeamIDs:   []string{team2.ID, team1.ID},
		SeedByElo: true,
	})
	if err != nil {
		_ = store.Close()
		t.Fatalf("CreateTournament team failed: %v", err)
	}
	if len(detail.Teams) != 2 || detail.Teams[0].ID != team1.ID {
		_ = store.Close()
		t.Fatalf("expected team1 seeded #1, got %+v", detail.Teams)
	}

	m := detail.Matches[0]
	_, _ = svc.ReportMatchResult(ctx, app.ReportMatchInput{TournamentID: detail.Tournament.ID, MatchID: m.ID, ReporterID: m.PlayerA, ScoreA: 2, ScoreB: 0})
	_, _ = svc.ReportMatchResult(ctx, app.ReportMatchInput{TournamentID: detail.Tournament.ID, MatchID: m.ID, ReporterID: m.PlayerB, ScoreA: 2, ScoreB: 0})
	_ = store.Close()

	reopened, err := sqlite.Open(dbPath)
	if err != nil {
		t.Fatalf("reopen failed: %v", err)
	}
	defer func() { _ = reopened.Close() }()

	svc2 := app.NewService(reopened)
	loaded, err := svc2.GetTournamentDetail(ctx, detail.Tournament.ID)
	if err != nil || loaded.Tournament.Status != app.TournamentStatusCompleted {
		t.Fatalf("reopened GetTournamentDetail = %+v, err=%v", loaded.Tournament, err)
	}
	p1Ratings, _ := reopened.GetPlayerSportRatings(ctx, "p1")
	p2Ratings, _ := reopened.GetPlayerSportRatings(ctx, p2.ID)
	if len(p1Ratings) != 1 || p1Ratings[0].Elo <= 1320 || len(p2Ratings) != 0 {
		t.Fatalf("unexpected member sport ratings after team match: p1=%+v p2=%+v", p1Ratings, p2Ratings)
	}
}
