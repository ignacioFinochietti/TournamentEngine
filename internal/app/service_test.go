package app

import (
	"context"
	"errors"
	"maps"
	"slices"
	"testing"
	"time"

	"tournament-engine/domain"
)

type stubState struct {
	players           map[string]Player
	byHandle          map[string]string
	sportRatings      map[string]map[string]SportRating
	teams             map[string]Team
	teamMembers       map[string][]string
	teamSportRatings  map[string]map[string]TeamSportRating
	tournaments       map[string]Tournament
	tournamentOrder   []string
	tournamentPlayers map[string][]string
	tournamentTeams   map[string][]string
	matches           map[string]domain.Match
	tournamentMatches map[string][]string
	history           []RatingHistoryEntry
	nextHistoryID     int64
}

func newStubState() stubState {
	return stubState{
		players:           make(map[string]Player),
		byHandle:          make(map[string]string),
		sportRatings:      make(map[string]map[string]SportRating),
		teams:             make(map[string]Team),
		teamMembers:       make(map[string][]string),
		teamSportRatings:  make(map[string]map[string]TeamSportRating),
		tournaments:       make(map[string]Tournament),
		tournamentPlayers: make(map[string][]string),
		tournamentTeams:   make(map[string][]string),
		matches:           make(map[string]domain.Match),
		tournamentMatches: make(map[string][]string),
		nextHistoryID:     1,
	}
}

func (s stubState) clone() stubState {
	cp := newStubState()
	maps.Copy(cp.players, s.players)
	maps.Copy(cp.byHandle, s.byHandle)
	for pid, bySport := range s.sportRatings {
		cp.sportRatings[pid] = make(map[string]SportRating, len(bySport))
		maps.Copy(cp.sportRatings[pid], bySport)
	}
	maps.Copy(cp.teams, s.teams)
	for tid, mids := range s.teamMembers {
		cp.teamMembers[tid] = slices.Clone(mids)
	}
	for tid, bySport := range s.teamSportRatings {
		cp.teamSportRatings[tid] = make(map[string]TeamSportRating, len(bySport))
		maps.Copy(cp.teamSportRatings[tid], bySport)
	}
	maps.Copy(cp.tournaments, s.tournaments)
	cp.tournamentOrder = slices.Clone(s.tournamentOrder)
	for k, v := range s.tournamentPlayers {
		cp.tournamentPlayers[k] = slices.Clone(v)
	}
	for k, v := range s.tournamentTeams {
		cp.tournamentTeams[k] = slices.Clone(v)
	}
	maps.Copy(cp.matches, s.matches)
	for k, v := range s.tournamentMatches {
		cp.tournamentMatches[k] = slices.Clone(v)
	}
	cp.history = slices.Clone(s.history)
	cp.nextHistoryID = s.nextHistoryID
	return cp
}

type stubStore struct {
	state           stubState
	failUpdateEloOn string
}

func newStubStore() *stubStore {
	return &stubStore{state: newStubState()}
}

func (s *stubStore) InTx(ctx context.Context, fn func(repo Repository) error) error {
	snapshot := s.state.clone()
	if err := fn(s); err != nil {
		s.state = snapshot
		return err
	}
	return nil
}

func (s *stubStore) CreatePlayer(_ context.Context, p Player) error {
	if _, exists := s.state.byHandle[p.Handle]; exists {
		return ErrConflict
	}
	s.state.players[p.ID] = p
	s.state.byHandle[p.Handle] = p.ID
	return nil
}

func (s *stubStore) GetPlayerByID(_ context.Context, id string) (Player, error) {
	p, ok := s.state.players[id]
	if !ok {
		return Player{}, ErrNotFound
	}
	return p, nil
}

func (s *stubStore) GetPlayerByHandle(_ context.Context, handle string) (Player, error) {
	id, ok := s.state.byHandle[handle]
	if !ok {
		return Player{}, ErrNotFound
	}
	return s.state.players[id], nil
}

func (s *stubStore) ListPlayers(_ context.Context) ([]Player, error) {
	out := make([]Player, 0, len(s.state.players))
	for _, p := range s.state.players {
		out = append(out, p)
	}
	return out, nil
}

func (s *stubStore) UpdatePlayerElo(_ context.Context, playerID string, newElo int) error {
	if s.failUpdateEloOn == playerID {
		return errors.New("simulated elo persistence failure")
	}
	p, ok := s.state.players[playerID]
	if !ok {
		return ErrNotFound
	}
	p.Elo = newElo
	s.state.players[playerID] = p
	return nil
}

func (s *stubStore) CreateTournament(_ context.Context, t Tournament, playerIDs []string, matches []domain.Match) error {
	s.state.tournaments[t.ID] = t
	s.state.tournamentOrder = append(s.state.tournamentOrder, t.ID)
	s.state.tournamentPlayers[t.ID] = slices.Clone(playerIDs)
	for _, m := range matches {
		s.state.matches[m.ID] = m
		s.state.tournamentMatches[t.ID] = append(s.state.tournamentMatches[t.ID], m.ID)
	}
	return nil
}

func (s *stubStore) GetTournamentByID(_ context.Context, id string) (Tournament, error) {
	t, ok := s.state.tournaments[id]
	if !ok {
		return Tournament{}, ErrNotFound
	}
	return t, nil
}

func (s *stubStore) ListTournaments(_ context.Context) ([]Tournament, error) {
	out := make([]Tournament, 0, len(s.state.tournamentOrder))
	for i := len(s.state.tournamentOrder) - 1; i >= 0; i-- {
		out = append(out, s.state.tournaments[s.state.tournamentOrder[i]])
	}
	return out, nil
}

func (s *stubStore) UpdateTournamentStatus(_ context.Context, tournamentID, status, winnerID string) error {
	t, ok := s.state.tournaments[tournamentID]
	if !ok {
		return ErrNotFound
	}
	t.Status = status
	t.WinnerID = winnerID
	s.state.tournaments[tournamentID] = t
	return nil
}

func (s *stubStore) ListTournamentPlayers(_ context.Context, tournamentID string) ([]Player, error) {
	ids, ok := s.state.tournamentPlayers[tournamentID]
	if !ok {
		return nil, ErrNotFound
	}
	out := make([]Player, 0, len(ids))
	for _, id := range ids {
		out = append(out, s.state.players[id])
	}
	return out, nil
}

func (s *stubStore) GetMatchByID(_ context.Context, matchID string) (domain.Match, error) {
	m, ok := s.state.matches[matchID]
	if !ok {
		return domain.Match{}, ErrNotFound
	}
	return m, nil
}

func (s *stubStore) ListMatchesByTournament(_ context.Context, tournamentID string) ([]domain.Match, error) {
	ids := s.state.tournamentMatches[tournamentID]
	out := make([]domain.Match, 0, len(ids))
	for _, id := range ids {
		out = append(out, s.state.matches[id])
	}
	return out, nil
}

func (s *stubStore) UpdateMatch(_ context.Context, m domain.Match) error {
	if _, ok := s.state.matches[m.ID]; !ok {
		return ErrNotFound
	}
	s.state.matches[m.ID] = m
	return nil
}

func (s *stubStore) InsertRatingChange(_ context.Context, tournamentID string, change domain.RatingChange) error {
	sport := ""
	if trn, ok := s.state.tournaments[tournamentID]; ok {
		sport = trn.Sport
	}
	entry := RatingHistoryEntry{
		ID:           s.state.nextHistoryID,
		TournamentID: tournamentID,
		Sport:        sport,
		RatingChange: change,
	}
	s.state.nextHistoryID++
	s.state.history = append(s.state.history, entry)
	return nil
}

func (s *stubStore) GetPlayerSportRatings(_ context.Context, playerID string) ([]SportRating, error) {
	bySport := s.state.sportRatings[playerID]
	out := make([]SportRating, 0, len(bySport))
	for _, r := range bySport {
		out = append(out, r)
	}
	slices.SortFunc(out, func(a, b SportRating) int {
		return cmpCompareStrings(a.Sport, b.Sport)
	})
	return out, nil
}

func (s *stubStore) ListSportRatingsBySport(_ context.Context, sport string) ([]SportRating, error) {
	var out []SportRating
	for _, bySport := range s.state.sportRatings {
		if r, ok := bySport[sport]; ok {
			out = append(out, r)
		}
	}
	slices.SortFunc(out, func(a, b SportRating) int {
		if b.Elo != a.Elo {
			return b.Elo - a.Elo
		}
		return cmpCompareStrings(a.PlayerID, b.PlayerID)
	})
	return out, nil
}

func (s *stubStore) UpsertPlayerSportRating(_ context.Context, rating SportRating) error {
	if _, ok := s.state.players[rating.PlayerID]; !ok {
		return ErrNotFound
	}
	bySport, ok := s.state.sportRatings[rating.PlayerID]
	if !ok {
		bySport = make(map[string]SportRating)
		s.state.sportRatings[rating.PlayerID] = bySport
	}
	bySport[rating.Sport] = rating
	return nil
}

func (s *stubStore) ListDistinctSports(_ context.Context) ([]string, error) {
	seen := make(map[string]struct{})
	for _, bySport := range s.state.sportRatings {
		for sport := range bySport {
			if sport != "" {
				seen[sport] = struct{}{}
			}
		}
	}
	for _, trn := range s.state.tournaments {
		if norm := NormalizeSport(trn.Sport); norm != "" {
			seen[norm] = struct{}{}
		}
	}
	out := make([]string, 0, len(seen))
	for sport := range seen {
		out = append(out, sport)
	}
	slices.Sort(out)
	return out, nil
}

func cmpCompareStrings(a, b string) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

func (s *stubStore) CreateTeam(_ context.Context, team Team, memberIDs []string) error {
	s.state.teams[team.ID] = team
	s.state.teamMembers[team.ID] = slices.Clone(memberIDs)
	return nil
}

func (s *stubStore) GetTeamByID(_ context.Context, id string) (Team, error) {
	team, ok := s.state.teams[id]
	if !ok {
		return Team{}, ErrNotFound
	}
	memberIDs := s.state.teamMembers[id]
	members := make([]Player, len(memberIDs))
	for i, pid := range memberIDs {
		members[i] = s.state.players[pid]
	}
	team.Members = members
	return team, nil
}

func (s *stubStore) ListTeams(ctx context.Context) ([]Team, error) {
	out := make([]Team, 0, len(s.state.teams))
	for id := range s.state.teams {
		team, err := s.GetTeamByID(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, team)
	}
	return out, nil
}

func (s *stubStore) GetTeamSportRating(_ context.Context, teamID, sport string) (TeamSportRating, bool, error) {
	bySport := s.state.teamSportRatings[teamID]
	r, ok := bySport[sport]
	return r, ok, nil
}

func (s *stubStore) UpsertTeamSportRating(_ context.Context, rating TeamSportRating) error {
	if _, ok := s.state.teams[rating.TeamID]; !ok {
		return ErrNotFound
	}
	bySport, ok := s.state.teamSportRatings[rating.TeamID]
	if !ok {
		bySport = make(map[string]TeamSportRating)
		s.state.teamSportRatings[rating.TeamID] = bySport
	}
	bySport[rating.Sport] = rating
	return nil
}

func (s *stubStore) CreateTeamTournament(_ context.Context, t Tournament, teamIDs []string, matches []domain.Match) error {
	s.state.tournaments[t.ID] = t
	s.state.tournamentOrder = append(s.state.tournamentOrder, t.ID)
	s.state.tournamentTeams[t.ID] = slices.Clone(teamIDs)
	for _, m := range matches {
		s.state.matches[m.ID] = m
		s.state.tournamentMatches[t.ID] = append(s.state.tournamentMatches[t.ID], m.ID)
	}
	return nil
}

func (s *stubStore) ListTournamentTeams(ctx context.Context, tournamentID string) ([]Team, error) {
	ids, ok := s.state.tournamentTeams[tournamentID]
	if !ok {
		return nil, ErrNotFound
	}
	out := make([]Team, 0, len(ids))
	for _, id := range ids {
		team, err := s.GetTeamByID(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, team)
	}
	return out, nil
}

func (s *stubStore) ListRatingHistoryByPlayer(_ context.Context, playerID string) ([]RatingHistoryEntry, error) {
	var out []RatingHistoryEntry
	for i := len(s.state.history) - 1; i >= 0; i-- {
		if s.state.history[i].PlayerID == playerID {
			out = append(out, s.state.history[i])
		}
	}
	return out, nil
}

func (s *stubStore) ListAllRatingHistory(_ context.Context) ([]RatingHistoryEntry, error) {
	return slices.Clone(s.state.history), nil
}

func newTestService(store Store) *Service {
	seq := 0
	baseTime := time.Date(2026, 11, 26, 14, 0, 0, 0, time.UTC)
	svc := NewService(store)
	svc.now = func() time.Time {
		baseTime = baseTime.Add(time.Minute)
		return baseTime
	}
	svc.newID = func(prefix string) string {
		seq++
		return prefix + "_" + string(rune('a'+seq-1))
	}
	return svc
}

func TestCreatePlayer(t *testing.T) {
	ctx := context.Background()
	svc := newTestService(newStubStore())

	p, err := svc.CreatePlayer(ctx, CreatePlayerInput{
		Handle: "  Alice_01 ",
		Name:   "  Alice Perez ",
	})
	if err != nil {
		t.Fatalf("CreatePlayer unexpected error: %v", err)
	}
	if p.Handle != "alice_01" {
		t.Errorf("Handle = %q, want %q", p.Handle, "alice_01")
	}
	if p.Name != "Alice Perez" {
		t.Errorf("Name = %q, want %q", p.Name, "Alice Perez")
	}
	if p.Elo != domain.DefaultRating {
		t.Errorf("Elo = %d, want %d", p.Elo, domain.DefaultRating)
	}

	custom, err := svc.CreatePlayer(ctx, CreatePlayerInput{
		Handle:     "pro-99",
		Name:       "Pro Player",
		InitialElo: 1550,
	})
	if err != nil || custom.Elo != 1550 {
		t.Fatalf("custom player = %+v, err=%v", custom, err)
	}

	badInputs := []struct {
		name string
		in   CreatePlayerInput
	}{
		{name: "handle too short", in: CreatePlayerInput{Handle: "a", Name: "Short"}},
		{name: "handle starts with hyphen", in: CreatePlayerInput{Handle: "-alice", Name: "Alice"}},
		{name: "handle with spaces", in: CreatePlayerInput{Handle: "bad handle", Name: "Bad"}},
		{name: "empty name", in: CreatePlayerInput{Handle: "valid_user", Name: "   "}},
		{name: "negative elo", in: CreatePlayerInput{Handle: "valid_two", Name: "Valid", InitialElo: -10}},
	}
	for _, tc := range badInputs {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := svc.CreatePlayer(ctx, tc.in); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("CreatePlayer error = %v, want ErrInvalidInput", err)
			}
		})
	}
}

func TestCreateTournamentAndSeeding(t *testing.T) {
	ctx := context.Background()
	store := newStubStore()
	svc := newTestService(store)

	pLow, _ := svc.CreatePlayer(ctx, CreatePlayerInput{Handle: "low", Name: "Low", InitialElo: 1000})
	pHigh, _ := svc.CreatePlayer(ctx, CreatePlayerInput{Handle: "high", Name: "High", InitialElo: 1600})
	pMid, _ := svc.CreatePlayer(ctx, CreatePlayerInput{Handle: "mid", Name: "Mid", InitialElo: 1300})

	detail, err := svc.CreateTournament(ctx, CreateTournamentInput{
		Name:      "Padel Open",
		Sport:     "padel",
		Format:    domain.FormatSingleElimination,
		PlayerIDs: []string{pLow.ID, pHigh.ID, pMid.ID},
		SeedByElo: true,
	})
	if err != nil {
		t.Fatalf("CreateTournament failed: %v", err)
	}
	if detail.Tournament.KFactor != domain.DefaultKFactor {
		t.Errorf("KFactor = %v, want %v", detail.Tournament.KFactor, domain.DefaultKFactor)
	}
	if detail.Tournament.Status != TournamentStatusActive {
		t.Errorf("Status = %q, want active", detail.Tournament.Status)
	}
	if detail.Players[0].ID != pHigh.ID || detail.Players[2].ID != pLow.ID {
		t.Fatalf("expected Elo descending seed order, got %+v", detail.Players)
	}
	// Top Elo seed must receive the Round 1 bye and be auto-promoted to final SlotA.
	finalMatch := detail.Matches[len(detail.Matches)-1]
	if finalMatch.PlayerA != pHigh.ID {
		t.Errorf("expected top seed %s in final PlayerA via bye, got %q", pHigh.ID, finalMatch.PlayerA)
	}

	if _, err := svc.CreateTournament(ctx, CreateTournamentInput{
		Name:      "Missing Player",
		Sport:     "padel",
		Format:    domain.FormatLeague,
		PlayerIDs: []string{pLow.ID, "missing"},
	}); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing player err = %v, want ErrNotFound", err)
	}
	if _, err := svc.CreateTournament(ctx, CreateTournamentInput{
		Name:      "Bad Format",
		Sport:     "padel",
		Format:    domain.Format("swiss"),
		PlayerIDs: []string{pLow.ID, pHigh.ID},
	}); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("bad format err = %v, want ErrInvalidInput", err)
	}
	if _, err := svc.CreateTournament(ctx, CreateTournamentInput{
		Name:      "Negative K",
		Sport:     "padel",
		Format:    domain.FormatLeague,
		PlayerIDs: []string{pLow.ID, pHigh.ID},
		KFactor:   -5,
	}); !errors.Is(err, domain.ErrInvalidKFactor) {
		t.Errorf("negative K err = %v, want ErrInvalidKFactor", err)
	}
}

func TestMatchLifecycleAndTxRollback(t *testing.T) {
	ctx := context.Background()
	store := newStubStore()
	svc := newTestService(store)

	p1, _ := svc.CreatePlayer(ctx, CreatePlayerInput{Handle: "p1", Name: "P1"})
	p2, _ := svc.CreatePlayer(ctx, CreatePlayerInput{Handle: "p2", Name: "P2"})
	p3, _ := svc.CreatePlayer(ctx, CreatePlayerInput{Handle: "p3", Name: "P3"})

	detail, err := svc.CreateTournament(ctx, CreateTournamentInput{
		Name:      "Cup",
		Sport:     "f5",
		Format:    domain.FormatSingleElimination,
		PlayerIDs: []string{p1.ID, p2.ID, p3.ID},
	})
	if err != nil {
		t.Fatalf("CreateTournament failed: %v", err)
	}

	// Find semi-final (the non-bye R1 match).
	var semi, final domain.Match
	for _, m := range detail.Matches {
		if m.Round == 1 && !m.IsBye {
			semi = m
		}
		if m.Round == 2 {
			final = m
		}
	}

	// Report first score -> reported, no Elo changes, no promotion.
	out1, err := svc.ReportMatchResult(ctx, ReportMatchInput{
		TournamentID: detail.Tournament.ID,
		MatchID:      semi.ID,
		ReporterID:   semi.PlayerA,
		ScoreA:       3,
		ScoreB:       1,
	})
	if err != nil {
		t.Fatalf("first report failed: %v", err)
	}
	if out1.Match.Status != domain.StatusReported || len(out1.RatingChanges) != 0 || out1.AdvancedMatch != nil {
		t.Fatalf("unexpected first report output: %+v", out1)
	}

	// Conflicting report -> disputed, no Elo changes.
	outDispute, err := svc.ReportMatchResult(ctx, ReportMatchInput{
		TournamentID: detail.Tournament.ID,
		MatchID:      semi.ID,
		ReporterID:   semi.PlayerB,
		ScoreA:       1,
		ScoreB:       3,
	})
	if err != nil {
		t.Fatalf("dispute report failed: %v", err)
	}
	if outDispute.Match.Status != domain.StatusDisputed || len(outDispute.RatingChanges) != 0 {
		t.Fatalf("unexpected dispute output: %+v", outDispute)
	}

	// Simulate transactional failure mid-commit during ResolveMatchDispute -> rollback everything.
	store.failUpdateEloOn = semi.PlayerB
	if _, err := svc.ResolveMatchDispute(ctx, ResolveDisputeInput{
		TournamentID: detail.Tournament.ID,
		MatchID:      semi.ID,
		ScoreA:       3,
		ScoreB:       1,
	}); err == nil {
		t.Fatal("expected error when UpdatePlayerElo fails inside tx")
	}
	store.failUpdateEloOn = ""

	rolledBackMatch, _ := store.GetMatchByID(ctx, semi.ID)
	if rolledBackMatch.Status != domain.StatusDisputed {
		t.Fatalf("match status not rolled back: got %q, want disputed", rolledBackMatch.Status)
	}
	if pA, _ := store.GetPlayerByID(ctx, semi.PlayerA); pA.Elo != 1200 {
		t.Fatalf("playerA Elo mutated despite tx rollback: %d", pA.Elo)
	}

	// Resolve dispute cleanly -> confirms, advances winner, updates Elo, tournament still active.
	outResolved, err := svc.ResolveMatchDispute(ctx, ResolveDisputeInput{
		TournamentID: detail.Tournament.ID,
		MatchID:      semi.ID,
		ScoreA:       3,
		ScoreB:       1,
	})
	if err != nil {
		t.Fatalf("ResolveMatchDispute failed: %v", err)
	}
	if outResolved.Match.Status != domain.StatusConfirmed {
		t.Fatalf("status = %q, want confirmed", outResolved.Match.Status)
	}
	if outResolved.AdvancedMatch == nil || outResolved.AdvancedMatch.ID != final.ID || outResolved.AdvancedMatch.PlayerB != semi.PlayerA {
		t.Fatalf("winner not promoted into final PlayerB: %+v", outResolved.AdvancedMatch)
	}
	if len(outResolved.RatingChanges) != 2 {
		t.Fatalf("expected 2 rating changes, got %d", len(outResolved.RatingChanges))
	}

	// Complete final via mutual confirmation -> tournament becomes completed.
	_, err = svc.ReportMatchResult(ctx, ReportMatchInput{
		TournamentID: detail.Tournament.ID,
		MatchID:      final.ID,
		ReporterID:   p1.ID,
		ScoreA:       2,
		ScoreB:       0,
	})
	if err != nil {
		t.Fatalf("final report 1 failed: %v", err)
	}
	outFinal, err := svc.ReportMatchResult(ctx, ReportMatchInput{
		TournamentID: detail.Tournament.ID,
		MatchID:      final.ID,
		ReporterID:   semi.PlayerA,
		ScoreA:       2,
		ScoreB:       0,
	})
	if err != nil {
		t.Fatalf("final report 2 failed: %v", err)
	}
	if outFinal.TournamentStatus != TournamentStatusCompleted || outFinal.TournamentWinnerID != p1.ID {
		t.Fatalf("expected completed tournament with winner %s, got status=%q winner=%q", p1.ID, outFinal.TournamentStatus, outFinal.TournamentWinnerID)
	}

	// Wrong tournament ID returns ErrNotFound.
	if _, err := svc.ReportMatchResult(ctx, ReportMatchInput{
		TournamentID: "other-tour",
		MatchID:      final.ID,
		ReporterID:   p1.ID,
		ScoreA:       1,
		ScoreB:       0,
	}); !errors.Is(err, ErrNotFound) {
		t.Errorf("wrong tournament error = %v, want ErrNotFound", err)
	}

	// Check leaderboard and public profile.
	board, err := svc.GetLeaderboard(ctx)
	if err != nil || len(board) != 3 {
		t.Fatalf("leaderboard = %+v, err=%v", board, err)
	}
	if board[0].Player.ID != p1.ID || board[0].Rank != 1 {
		t.Errorf("expected p1 at rank 1, got %+v", board[0])
	}

	profile, err := svc.GetPublicProfileByHandle(ctx, "P1")
	if err != nil {
		t.Fatalf("GetPublicProfileByHandle failed: %v", err)
	}
	if profile.Rank != 1 || profile.Stats.Played != 1 || profile.Stats.Wins != 1 || len(profile.RatingHistory) != 1 {
		t.Fatalf("unexpected p1 profile: %+v", profile)
	}
}

func TestGetTournamentDetail(t *testing.T) {
	ctx := context.Background()
	svc := newTestService(newStubStore())

	players := make([]Player, 4)
	ids := make([]string, 4)
	for i := range 4 {
		p, err := svc.CreatePlayer(ctx, CreatePlayerInput{
			Handle: "grp_p" + string(rune('1'+i)),
			Name:   "Player " + string(rune('1'+i)),
		})
		if err != nil {
			t.Fatalf("CreatePlayer failed: %v", err)
		}
		players[i] = p
		ids[i] = p.ID
	}

	t.Run("league detail populates standings", func(t *testing.T) {
		created, err := svc.CreateTournament(ctx, CreateTournamentInput{
			Name:      "F5 League",
			Sport:     "f5",
			Format:    domain.FormatLeague,
			PlayerIDs: ids[:3],
		})
		if err != nil {
			t.Fatalf("CreateTournament league failed: %v", err)
		}
		if len(created.Standings) != 3 {
			t.Fatalf("pre-match league standings = %d, want 3", len(created.Standings))
		}

		m := created.Matches[0]
		if _, err := svc.ReportMatchResult(ctx, ReportMatchInput{
			TournamentID: created.Tournament.ID,
			MatchID:      m.ID,
			ReporterID:   m.PlayerA,
			ScoreA:       2,
			ScoreB:       1,
		}); err != nil {
			t.Fatalf("report 1 failed: %v", err)
		}
		if _, err := svc.ReportMatchResult(ctx, ReportMatchInput{
			TournamentID: created.Tournament.ID,
			MatchID:      m.ID,
			ReporterID:   m.PlayerB,
			ScoreA:       2,
			ScoreB:       1,
		}); err != nil {
			t.Fatalf("report 2 failed: %v", err)
		}

		detail, err := svc.GetTournamentDetail(ctx, created.Tournament.ID)
		if err != nil {
			t.Fatalf("GetTournamentDetail failed: %v", err)
		}
		if len(detail.Standings) != 3 || detail.Standings[0].PlayerID != m.PlayerA || detail.Standings[0].Points != 3 {
			t.Fatalf("unexpected league standings after match: %+v", detail.Standings)
		}
	})

	t.Run("groups detail populates pre-match and post-match group standings", func(t *testing.T) {
		created, err := svc.CreateTournament(ctx, CreateTournamentInput{
			Name:      "Padel Groups",
			Sport:     "padel",
			Format:    domain.FormatGroups,
			PlayerIDs: ids,
			NumGroups: 2,
		})
		if err != nil {
			t.Fatalf("CreateTournament groups failed: %v", err)
		}
		if len(created.GroupStandings["A"]) != 2 || len(created.GroupStandings["B"]) != 2 {
			t.Fatalf("expected 2 players per group pre-match, got %+v", created.GroupStandings)
		}

		m := created.Matches[0]
		_, _ = svc.ReportMatchResult(ctx, ReportMatchInput{
			TournamentID: created.Tournament.ID,
			MatchID:      m.ID,
			ReporterID:   m.PlayerA,
			ScoreA:       6,
			ScoreB:       4,
		})
		_, _ = svc.ReportMatchResult(ctx, ReportMatchInput{
			TournamentID: created.Tournament.ID,
			MatchID:      m.ID,
			ReporterID:   m.PlayerB,
			ScoreA:       6,
			ScoreB:       4,
		})

		detail, err := svc.GetTournamentDetail(ctx, created.Tournament.ID)
		if err != nil {
			t.Fatalf("GetTournamentDetail failed: %v", err)
		}
		groupA := detail.GroupStandings[m.Group]
		if len(groupA) != 2 || groupA[0].PlayerID != m.PlayerA || groupA[0].Points != 3 {
			t.Fatalf("unexpected group %s standings: %+v", m.Group, groupA)
		}
		if len(detail.Standings) != 0 {
			t.Fatalf("expected empty flat standings for groups format, got %+v", detail.Standings)
		}
	})
}

func TestPerSportEloIsolationAndSeeding(t *testing.T) {
	ctx := context.Background()
	svc := newTestService(newStubStore())

	alice, _ := svc.CreatePlayer(ctx, CreatePlayerInput{Handle: "alice", Name: "Alice"})
	bob, _ := svc.CreatePlayer(ctx, CreatePlayerInput{Handle: "bob", Name: "Bob"})
	carol, _ := svc.CreatePlayer(ctx, CreatePlayerInput{Handle: "carol", Name: "Carol"})

	// 1. Alice beats Bob in Football 5 -> only football 5 Elo moves.
	f5, err := svc.CreateTournament(ctx, CreateTournamentInput{
		Name:      "F5 Match",
		Sport:     "  Football   5 ",
		Format:    domain.FormatSingleElimination,
		PlayerIDs: []string{alice.ID, bob.ID},
	})
	if err != nil {
		t.Fatalf("CreateTournament f5 failed: %v", err)
	}
	f5Match := f5.Matches[0]
	_, _ = svc.ReportMatchResult(ctx, ReportMatchInput{
		TournamentID: f5.Tournament.ID,
		MatchID:      f5Match.ID,
		ReporterID:   f5Match.PlayerA,
		ScoreA:       3,
		ScoreB:       1,
	})
	f5Out, err := svc.ReportMatchResult(ctx, ReportMatchInput{
		TournamentID: f5.Tournament.ID,
		MatchID:      f5Match.ID,
		ReporterID:   f5Match.PlayerB,
		ScoreA:       3,
		ScoreB:       1,
	})
	if err != nil {
		t.Fatalf("f5 confirm failed: %v", err)
	}
	if f5Out.RatingChanges[0].RatingAfter <= domain.DefaultRating {
		t.Fatalf("expected Alice f5 Elo > 1200, got %+v", f5Out.RatingChanges[0])
	}
	aliceF5Elo := f5Out.RatingChanges[0].RatingAfter
	bobF5Elo := f5Out.RatingChanges[1].RatingAfter

	// 2. Padel starts completely fresh at 1200 (zero cross-sport leakage); Bob beats Alice in Padel.
	padel, err := svc.CreateTournament(ctx, CreateTournamentInput{
		Name:      "Padel Match",
		Sport:     "Padel",
		Format:    domain.FormatSingleElimination,
		PlayerIDs: []string{alice.ID, bob.ID},
		SeedByElo: true,
	})
	if err != nil {
		t.Fatalf("CreateTournament padel failed: %v", err)
	}
	for _, p := range padel.Players {
		if p.Elo != domain.DefaultRating {
			t.Errorf("padel starting Elo for %s = %d, want %d (isolated from football 5)", p.Handle, p.Elo, domain.DefaultRating)
		}
	}
	pm := padel.Matches[0]
	// Force Bob as winner regardless of slot order.
	sA, sB := 0, 2
	if pm.PlayerA == bob.ID {
		sA, sB = 2, 0
	}
	_, _ = svc.ReportMatchResult(ctx, ReportMatchInput{
		TournamentID: padel.Tournament.ID,
		MatchID:      pm.ID,
		ReporterID:   pm.PlayerA,
		ScoreA:       sA,
		ScoreB:       sB,
	})
	if _, err := svc.ReportMatchResult(ctx, ReportMatchInput{
		TournamentID: padel.Tournament.ID,
		MatchID:      pm.ID,
		ReporterID:   pm.PlayerB,
		ScoreA:       sA,
		ScoreB:       sB,
	}); err != nil {
		t.Fatalf("padel confirm failed: %v", err)
	}

	// 3. Seeded Football 5 places Alice as seed #1 (higher f5 Elo), while seeded Padel places Bob as seed #1.
	f5Next, err := svc.CreateTournament(ctx, CreateTournamentInput{
		Name:      "F5 Cup 2",
		Sport:     "football 5",
		Format:    domain.FormatSingleElimination,
		PlayerIDs: []string{carol.ID, bob.ID, alice.ID},
		SeedByElo: true,
	})
	if err != nil {
		t.Fatalf("CreateTournament f5Next failed: %v", err)
	}
	if f5Next.Players[0].ID != alice.ID || f5Next.Players[0].Elo != aliceF5Elo {
		t.Errorf("f5 top seed = %+v, want alice with Elo %d", f5Next.Players[0], aliceF5Elo)
	}

	padelNext, err := svc.CreateTournament(ctx, CreateTournamentInput{
		Name:      "Padel Cup 2",
		Sport:     "PADEL",
		Format:    domain.FormatSingleElimination,
		PlayerIDs: []string{carol.ID, alice.ID, bob.ID},
		SeedByElo: true,
	})
	if err != nil {
		t.Fatalf("CreateTournament padelNext failed: %v", err)
	}
	if padelNext.Players[0].ID != bob.ID || padelNext.Players[0].Elo <= domain.DefaultRating {
		t.Errorf("padel top seed = %+v, want bob > %d", padelNext.Players[0], domain.DefaultRating)
	}

	// 4. Sport list, sport leaderboard, and sport profile breakdown isolate each sport.
	sports, err := svc.ListSports(ctx)
	if err != nil {
		t.Fatalf("ListSports failed: %v", err)
	}
	if !slices.Equal(sports, []string{"football 5", "padel"}) {
		t.Errorf("sports = %v, want [football 5 padel]", sports)
	}

	f5Board, err := svc.GetLeaderboardBySport(ctx, "Football 5")
	if err != nil || len(f5Board) != 2 || f5Board[0].Player.ID != alice.ID || f5Board[1].Player.Elo != bobF5Elo {
		t.Fatalf("unexpected f5 leaderboard: %+v, err=%v", f5Board, err)
	}
	padelBoard, err := svc.GetLeaderboardBySport(ctx, "padel")
	if err != nil || len(padelBoard) != 2 || padelBoard[0].Player.ID != bob.ID {
		t.Fatalf("unexpected padel leaderboard: %+v, err=%v", padelBoard, err)
	}

	aliceGlobal, err := svc.GetPublicProfileByHandle(ctx, "alice")
	if err != nil {
		t.Fatalf("GetPublicProfileByHandle failed: %v", err)
	}
	if len(aliceGlobal.SportRatings) != 2 {
		t.Fatalf("expected 2 sport_ratings entries for alice, got %+v", aliceGlobal.SportRatings)
	}

	alicePadel, err := svc.GetPublicProfileByHandleForSport(ctx, "alice", "padel")
	if err != nil {
		t.Fatalf("GetPublicProfileByHandleForSport failed: %v", err)
	}
	if alicePadel.Rank != 2 || alicePadel.Stats.Played != 1 || alicePadel.Stats.Losses != 1 || len(alicePadel.RatingHistory) != 1 || alicePadel.RatingHistory[0].Sport != "Padel" {
		t.Fatalf("unexpected alice padel profile: %+v", alicePadel)
	}
}

func TestTeamSeedingByMemberEloAndConditionalMemberUpdate(t *testing.T) {
	ctx := context.Background()
	store := newStubStore()
	svc := newTestService(store)

	alice, _ := svc.CreatePlayer(ctx, CreatePlayerInput{Handle: "alice", Name: "Alice"})
	bob, _ := svc.CreatePlayer(ctx, CreatePlayerInput{Handle: "bob", Name: "Bob"})
	carol, _ := svc.CreatePlayer(ctx, CreatePlayerInput{Handle: "carol", Name: "Carol"})
	dave, _ := svc.CreatePlayer(ctx, CreatePlayerInput{Handle: "dave", Name: "Dave"})

	// Give Alice (>1200) and Bob (<1200) an existing individual Padel rating; leave Carol and Dave unrated in Padel.
	seedTourney, err := svc.CreateTournament(ctx, CreateTournamentInput{
		Name:      "Padel Warmup",
		Sport:     "Padel",
		Format:    domain.FormatSingleElimination,
		PlayerIDs: []string{alice.ID, bob.ID},
	})
	if err != nil {
		t.Fatalf("CreateTournament warmup failed: %v", err)
	}
	wm := seedTourney.Matches[0]
	sA, sB := 2, 0
	if wm.PlayerA == bob.ID {
		sA, sB = 0, 2
	}
	_, _ = svc.ReportMatchResult(ctx, ReportMatchInput{TournamentID: seedTourney.Tournament.ID, MatchID: wm.ID, ReporterID: wm.PlayerA, ScoreA: sA, ScoreB: sB})
	_, _ = svc.ReportMatchResult(ctx, ReportMatchInput{TournamentID: seedTourney.Tournament.ID, MatchID: wm.ID, ReporterID: wm.PlayerB, ScoreA: sA, ScoreB: sB})

	aliceAfterWarmup, _ := svc.GetPublicProfileByHandleForSport(ctx, "alice", "padel")
	bobAfterWarmup, _ := svc.GetPublicProfileByHandleForSport(ctx, "bob", "padel")

	// Alice also wins a Chess match so her global Elo diverges from her Padel Elo.
	chessTourney, _ := svc.CreateTournament(ctx, CreateTournamentInput{
		Name:      "Chess Match",
		Sport:     "Chess",
		Format:    domain.FormatSingleElimination,
		PlayerIDs: []string{alice.ID, carol.ID},
	})
	cm := chessTourney.Matches[0]
	csA, csB := 1, 0
	if cm.PlayerA != alice.ID {
		csA, csB = 0, 1
	}
	_, _ = svc.ReportMatchResult(ctx, ReportMatchInput{TournamentID: chessTourney.Tournament.ID, MatchID: cm.ID, ReporterID: cm.PlayerA, ScoreA: csA, ScoreB: csB})
	_, _ = svc.ReportMatchResult(ctx, ReportMatchInput{TournamentID: chessTourney.Tournament.ID, MatchID: cm.ID, ReporterID: cm.PlayerB, ScoreA: csA, ScoreB: csB})
	aliceGlobalBeforeTeam, _ := store.GetPlayerByID(ctx, alice.ID)
	// Keep Carol unrated in Padel while giving Alice distinct global (1232) vs Padel (1216) Elo.
	if aliceGlobalBeforeTeam.Elo == aliceAfterWarmup.Player.Elo {
		t.Fatalf("expected distinct global (%d) vs Padel (%d) Elo for Alice", aliceGlobalBeforeTeam.Elo, aliceAfterWarmup.Player.Elo)
	}

	teamHigh, err := svc.CreateTeam(ctx, CreateTeamInput{
		Name:      "Team Alice+Carol",
		MemberIDs: []string{alice.ID, carol.ID},
	})
	if err != nil {
		t.Fatalf("CreateTeam high failed: %v", err)
	}
	teamLow, err := svc.CreateTeam(ctx, CreateTeamInput{
		Name:      "Team Bob+Dave",
		MemberIDs: []string{bob.ID, dave.ID},
	})
	if err != nil {
		t.Fatalf("CreateTeam low failed: %v", err)
	}

	// Verify overlapping player across teams is rejected.
	teamOverlap, _ := svc.CreateTeam(ctx, CreateTeamInput{
		Name:      "Overlap",
		MemberIDs: []string{alice.ID, dave.ID},
	})
	if _, err := svc.CreateTournament(ctx, CreateTournamentInput{
		Name:    "Bad Overlap",
		Sport:   "Padel",
		Format:  domain.FormatSingleElimination,
		TeamIDs: []string{teamHigh.ID, teamOverlap.ID},
	}); !errors.Is(err, domain.ErrDuplicatePlayer) {
		t.Fatalf("expected ErrDuplicatePlayer for overlapping team member, got %v", err)
	}

	// Pass lower-seeded team first and confirm seed_by_elo orders Team Alice+Carol #1 via members' Padel Elo.
	cup, err := svc.CreateTournament(ctx, CreateTournamentInput{
		Name:      "Padel Doubles",
		Sport:     "Padel",
		Format:    domain.FormatSingleElimination,
		TeamIDs:   []string{teamLow.ID, teamHigh.ID},
		SeedByElo: true,
	})
	if err != nil {
		t.Fatalf("CreateTournament team failed: %v", err)
	}
	if cup.Tournament.ParticipantType != ParticipantTypeTeam || !cup.Tournament.UpdateMemberElo {
		t.Fatalf("expected team tournament with UpdateMemberElo=true by default, got %+v", cup.Tournament)
	}
	if len(cup.Teams) != 2 || cup.Teams[0].ID != teamHigh.ID {
		t.Fatalf("expected %s seeded #1 via member Padel Elo, got %+v", teamHigh.ID, cup.Teams)
	}
	if cup.Teams[0].Elo <= domain.DefaultRating || cup.Teams[1].Elo >= domain.DefaultRating {
		t.Fatalf("unexpected team seeded Elos: high=%d low=%d", cup.Teams[0].Elo, cup.Teams[1].Elo)
	}

	// Team Alice+Carol beats Team Bob+Dave -> Alice & Bob (rated in padel) update; Carol & Dave (unrated) stay untouched!
	m := cup.Matches[0]
	tA, tB := 2, 1
	if m.PlayerA != teamHigh.ID {
		tA, tB = 1, 2
	}
	_, _ = svc.ReportMatchResult(ctx, ReportMatchInput{TournamentID: cup.Tournament.ID, MatchID: m.ID, ReporterID: m.PlayerA, ScoreA: tA, ScoreB: tB})
	out, err := svc.ReportMatchResult(ctx, ReportMatchInput{TournamentID: cup.Tournament.ID, MatchID: m.ID, ReporterID: m.PlayerB, ScoreA: tA, ScoreB: tB})
	if err != nil {
		t.Fatalf("confirm team match failed: %v", err)
	}
	// 2 team changes + 2 rated member changes (Alice + Bob), excluding Carol & Dave.
	if len(out.RatingChanges) != 4 {
		t.Fatalf("expected 4 rating changes (2 teams + 2 rated members), got %d: %+v", len(out.RatingChanges), out.RatingChanges)
	}

	aliceAfterTeam, _ := svc.GetPublicProfileByHandleForSport(ctx, "alice", "padel")
	aliceGlobalAfterTeam, _ := store.GetPlayerByID(ctx, alice.ID)
	bobAfterTeam, _ := svc.GetPublicProfileByHandleForSport(ctx, "bob", "padel")
	if aliceAfterTeam.Player.Elo <= aliceAfterWarmup.Player.Elo {
		t.Errorf("expected Alice Padel Elo to rise from %d, got %d", aliceAfterWarmup.Player.Elo, aliceAfterTeam.Player.Elo)
	}
	alicePadelDelta := aliceAfterTeam.Player.Elo - aliceAfterWarmup.Player.Elo
	if wantGlobal := aliceGlobalBeforeTeam.Elo + alicePadelDelta; aliceGlobalAfterTeam.Elo != wantGlobal {
		t.Errorf("Alice global Elo = %d, want %d (globalBefore %d + padelDelta %d)", aliceGlobalAfterTeam.Elo, wantGlobal, aliceGlobalBeforeTeam.Elo, alicePadelDelta)
	}
	if bobAfterTeam.Player.Elo >= bobAfterWarmup.Player.Elo {
		t.Errorf("expected Bob Padel Elo to drop from %d, got %d", bobAfterWarmup.Player.Elo, bobAfterTeam.Player.Elo)
	}
	carolRatings, _ := store.GetPlayerSportRatings(ctx, carol.ID)
	daveRatings, _ := store.GetPlayerSportRatings(ctx, dave.ID)
	if _, hasCarolPadel := findSportRating(carolRatings, "padel"); hasCarolPadel || len(daveRatings) != 0 {
		t.Fatalf("unrated Padel members must stay unrated in Padel after team match: carol=%+v dave=%+v", carolRatings, daveRatings)
	}

	// Second tournament with UpdateMemberElo = false: only team sport Elo changes; individual Elo stays frozen.
	disableMember := false
	frozenCup, err := svc.CreateTournament(ctx, CreateTournamentInput{
		Name:            "Exhibition Doubles",
		Sport:           "Padel",
		Format:          domain.FormatSingleElimination,
		TeamIDs:         []string{teamHigh.ID, teamLow.ID},
		UpdateMemberElo: &disableMember,
	})
	if err != nil {
		t.Fatalf("CreateTournament update_member_elo=false failed: %v", err)
	}
	if frozenCup.Tournament.UpdateMemberElo {
		t.Fatalf("expected UpdateMemberElo=false, got true")
	}
	fm := frozenCup.Matches[0]
	_, _ = svc.ReportMatchResult(ctx, ReportMatchInput{TournamentID: frozenCup.Tournament.ID, MatchID: fm.ID, ReporterID: fm.PlayerA, ScoreA: 0, ScoreB: 2})
	frozenOut, err := svc.ReportMatchResult(ctx, ReportMatchInput{TournamentID: frozenCup.Tournament.ID, MatchID: fm.ID, ReporterID: fm.PlayerB, ScoreA: 0, ScoreB: 2})
	if err != nil {
		t.Fatalf("confirm frozen match failed: %v", err)
	}
	if len(frozenOut.RatingChanges) != 2 {
		t.Fatalf("expected only 2 team rating changes when update_member_elo=false, got %d", len(frozenOut.RatingChanges))
	}
	aliceFrozen, _ := svc.GetPublicProfileByHandleForSport(ctx, "alice", "padel")
	if aliceFrozen.Player.Elo != aliceAfterTeam.Player.Elo {
		t.Errorf("Alice Padel Elo mutated despite update_member_elo=false: got %d, want %d", aliceFrozen.Player.Elo, aliceAfterTeam.Player.Elo)
	}
}
