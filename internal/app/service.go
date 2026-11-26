package app

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"

	"tournament-engine/domain"
)

var handlePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,31}$`)

// Service orchestrates tournament creation, match confirmation, bracket advancement,
// and Elo leaderboard updates across persistent storage.
type Service struct {
	store Store
	now   func() time.Time
	newID func(prefix string) string
}

// NewService constructs a Service backed by the supplied transactional Store.
func NewService(store Store) *Service {
	return &Service{
		store: store,
		now:   func() time.Time { return time.Now().UTC() },
		newID: randomID,
	}
}

func randomID(prefix string) string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
	}
	return prefix + "_" + hex.EncodeToString(b[:])
}

// CreatePlayer validates, normalizes, and registers a new competitor.
func (s *Service) CreatePlayer(ctx context.Context, in CreatePlayerInput) (Player, error) {
	handle := normalizeHandle(in.Handle)
	if !handlePattern.MatchString(handle) {
		return Player{}, fmt.Errorf("%w: handle must be 2-32 chars [a-z0-9_-] starting with alphanumeric", ErrInvalidInput)
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return Player{}, fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	if in.InitialElo < 0 {
		return Player{}, fmt.Errorf("%w: initial_elo cannot be negative", ErrInvalidInput)
	}
	elo := in.InitialElo
	if elo == 0 {
		elo = domain.DefaultRating
	}

	p := Player{
		ID:        s.newID("ply"),
		Handle:    handle,
		Name:      name,
		Elo:       elo,
		CreatedAt: s.now(),
	}
	if err := s.store.CreatePlayer(ctx, p); err != nil {
		return Player{}, err
	}
	return p, nil
}

// GetPlayer fetches a player by ID.
func (s *Service) GetPlayer(ctx context.Context, id string) (Player, error) {
	if strings.TrimSpace(id) == "" {
		return Player{}, fmt.Errorf("%w: player id is required", ErrInvalidInput)
	}
	return s.store.GetPlayerByID(ctx, id)
}

// ListPlayers returns all registered players ordered by Elo descending.
func (s *Service) ListPlayers(ctx context.Context) ([]Player, error) {
	players, err := s.store.ListPlayers(ctx)
	if err != nil {
		return nil, err
	}
	sortPlayersByElo(players)
	return players, nil
}

// GetLeaderboard computes live global Elo rankings and match record stats across all players.
func (s *Service) GetLeaderboard(ctx context.Context) ([]LeaderboardEntry, error) {
	players, err := s.store.ListPlayers(ctx)
	if err != nil {
		return nil, err
	}
	history, err := s.store.ListAllRatingHistory(ctx)
	if err != nil {
		return nil, err
	}
	return buildLeaderboard(players, history), nil
}

// GetLeaderboardBySport computes live Elo rankings scoped to a normalized sport,
// or falls back to the global leaderboard when sport is empty.
func (s *Service) GetLeaderboardBySport(ctx context.Context, sport string) ([]LeaderboardEntry, error) {
	sportKey := NormalizeSport(sport)
	if sportKey == "" {
		return s.GetLeaderboard(ctx)
	}

	ratings, err := s.store.ListSportRatingsBySport(ctx, sportKey)
	if err != nil {
		return nil, err
	}
	players, err := s.store.ListPlayers(ctx)
	if err != nil {
		return nil, err
	}
	history, err := s.store.ListAllRatingHistory(ctx)
	if err != nil {
		return nil, err
	}

	playersByID := make(map[string]Player, len(players))
	for _, p := range players {
		playersByID[p.ID] = p
	}

	ratedPlayers := make([]Player, 0, len(ratings))
	for _, r := range ratings {
		p, ok := playersByID[r.PlayerID]
		if !ok {
			continue
		}
		p.Elo = r.Elo
		ratedPlayers = append(ratedPlayers, p)
	}

	sportHistory := filterHistoryBySport(history, sportKey)
	return buildLeaderboard(ratedPlayers, sportHistory), nil
}

// ListSports returns all distinct normalized sports across tournaments and sport ratings.
func (s *Service) ListSports(ctx context.Context) ([]string, error) {
	return s.store.ListDistinctSports(ctx)
}

// GetPublicProfileByHandle returns a shareable player profile with global rank, stats, and Elo history.
func (s *Service) GetPublicProfileByHandle(ctx context.Context, handle string) (PlayerProfile, error) {
	return s.GetPublicProfileByHandleForSport(ctx, handle, "")
}

// GetPublicProfileByHandleForSport returns a shareable player profile optionally scoped to a sport,
// always including the player's per-sport rating breakdown.
func (s *Service) GetPublicProfileByHandleForSport(ctx context.Context, handle, sport string) (PlayerProfile, error) {
	normalized := normalizeHandle(handle)
	if normalized == "" {
		return PlayerProfile{}, fmt.Errorf("%w: handle is required", ErrInvalidInput)
	}
	player, err := s.store.GetPlayerByHandle(ctx, normalized)
	if err != nil {
		return PlayerProfile{}, err
	}
	sportRatings, err := s.store.GetPlayerSportRatings(ctx, player.ID)
	if err != nil {
		return PlayerProfile{}, err
	}
	history, err := s.store.ListRatingHistoryByPlayer(ctx, player.ID)
	if err != nil {
		return PlayerProfile{}, err
	}
	if history == nil {
		history = []RatingHistoryEntry{}
	}

	sportSummaries := buildSportRatingSummaries(sportRatings, history)
	sportKey := NormalizeSport(sport)

	var board []LeaderboardEntry
	if sportKey == "" {
		board, err = s.GetLeaderboard(ctx)
	} else {
		board, err = s.GetLeaderboardBySport(ctx, sportKey)
	}
	if err != nil {
		return PlayerProfile{}, err
	}

	var rank int
	var stats PlayerStats
	for _, entry := range board {
		if entry.Player.ID == player.ID {
			rank = entry.Rank
			stats = entry.Stats
			break
		}
	}

	if sportKey != "" {
		player.Elo = effectiveSportElo(player, sportKey, sportRatings)
		history = filterHistoryBySport(history, sportKey)
	}

	return PlayerProfile{
		Rank:          rank,
		Player:        player,
		Stats:         stats,
		SportRatings:  sportSummaries,
		RatingHistory: history,
	}, nil
}

// CreateTournament validates inputs, generates the tournament schedule via domain rules,
// and persists tournament, participants, and matches in a single transaction.
func (s *Service) CreateTournament(ctx context.Context, in CreateTournamentInput) (TournamentDetail, error) {
	name := strings.TrimSpace(in.Name)
	sport := strings.TrimSpace(in.Sport)
	if name == "" || sport == "" {
		return TournamentDetail{}, fmt.Errorf("%w: name and sport are required", ErrInvalidInput)
	}

	kFactor := in.KFactor
	if kFactor == 0 {
		kFactor = domain.DefaultKFactor
	}
	if math.IsNaN(kFactor) || math.IsInf(kFactor, 0) || kFactor < 0 {
		return TournamentDetail{}, domain.ErrInvalidKFactor
	}

	switch in.Format {
	case domain.FormatSingleElimination, domain.FormatLeague, domain.FormatGroups:
	default:
		return TournamentDetail{}, fmt.Errorf("%w: unsupported tournament format %q", ErrInvalidInput, in.Format)
	}

	if len(in.PlayerIDs) < 2 {
		return TournamentDetail{}, domain.ErrInsufficientPlayers
	}
	seen := make(map[string]struct{}, len(in.PlayerIDs))
	players := make([]Player, 0, len(in.PlayerIDs))
	for _, id := range in.PlayerIDs {
		if strings.TrimSpace(id) == "" {
			return TournamentDetail{}, domain.ErrInvalidPlayerID
		}
		if _, dup := seen[id]; dup {
			return TournamentDetail{}, domain.ErrDuplicatePlayer
		}
		seen[id] = struct{}{}

		p, err := s.store.GetPlayerByID(ctx, id)
		if err != nil {
			return TournamentDetail{}, err
		}
		players = append(players, p)
	}

	if err := s.applySportRatings(ctx, players, NormalizeSport(sport)); err != nil {
		return TournamentDetail{}, err
	}

	if in.SeedByElo {
		sortPlayersByElo(players)
	}

	seededIDs := extractPlayerIDs(players)
	tournamentID := s.newID("trn")

	var (
		matches []domain.Match
		err     error
	)
	switch in.Format {
	case domain.FormatSingleElimination:
		matches, err = domain.GenerateSingleElimination(tournamentID, seededIDs)
	case domain.FormatLeague:
		matches, err = domain.GenerateLeague(tournamentID, seededIDs)
	case domain.FormatGroups:
		matches, err = domain.GenerateGroups(tournamentID, seededIDs, in.NumGroups)
	}
	if err != nil {
		return TournamentDetail{}, err
	}

	t := Tournament{
		ID:        tournamentID,
		Name:      name,
		Sport:     sport,
		Format:    in.Format,
		NumGroups: in.NumGroups,
		KFactor:   kFactor,
		Status:    TournamentStatusActive,
		CreatedAt: s.now(),
	}
	if err := s.store.InTx(ctx, func(repo Repository) error {
		return repo.CreateTournament(ctx, t, seededIDs, matches)
	}); err != nil {
		return TournamentDetail{}, err
	}

	return buildTournamentDetail(t, players, matches), nil
}

// ListTournaments returns all tournaments ordered newest first.
func (s *Service) ListTournaments(ctx context.Context) ([]Tournament, error) {
	return s.store.ListTournaments(ctx)
}

// GetTournamentDetail loads a tournament with its seeded players, matches, and computed standings.
func (s *Service) GetTournamentDetail(ctx context.Context, tournamentID string) (TournamentDetail, error) {
	if strings.TrimSpace(tournamentID) == "" {
		return TournamentDetail{}, fmt.Errorf("%w: tournament id is required", ErrInvalidInput)
	}
	t, err := s.store.GetTournamentByID(ctx, tournamentID)
	if err != nil {
		return TournamentDetail{}, err
	}
	players, err := s.store.ListTournamentPlayers(ctx, tournamentID)
	if err != nil {
		return TournamentDetail{}, err
	}
	matches, err := s.store.ListMatchesByTournament(ctx, tournamentID)
	if err != nil {
		return TournamentDetail{}, err
	}
	if err := s.applySportRatings(ctx, players, NormalizeSport(t.Sport)); err != nil {
		return TournamentDetail{}, err
	}
	return buildTournamentDetail(t, players, matches), nil
}

// ReportMatchResult transitions a match on participant submission and, when confirmed,
// promotes the bracket winner and updates Elo ratings in one atomic transaction.
func (s *Service) ReportMatchResult(ctx context.Context, in ReportMatchInput) (MatchUpdateOutput, error) {
	if strings.TrimSpace(in.TournamentID) == "" || strings.TrimSpace(in.MatchID) == "" || strings.TrimSpace(in.ReporterID) == "" {
		return MatchUpdateOutput{}, fmt.Errorf("%w: tournament_id, match_id, and reporter_id are required", ErrInvalidInput)
	}
	return s.applyMatchMutation(ctx, in.TournamentID, in.MatchID, func(m *domain.Match) error {
		return domain.ReportResult(m, in.ReporterID, in.ScoreA, in.ScoreB)
	})
}

// ResolveMatchDispute settles a disputed match with authoritative organizer scores and,
// in the same transaction, promotes the winner and updates Elo ratings.
func (s *Service) ResolveMatchDispute(ctx context.Context, in ResolveDisputeInput) (MatchUpdateOutput, error) {
	if strings.TrimSpace(in.TournamentID) == "" || strings.TrimSpace(in.MatchID) == "" {
		return MatchUpdateOutput{}, fmt.Errorf("%w: tournament_id and match_id are required", ErrInvalidInput)
	}
	return s.applyMatchMutation(ctx, in.TournamentID, in.MatchID, func(m *domain.Match) error {
		return domain.ResolveDispute(m, in.ScoreA, in.ScoreB)
	})
}

func (s *Service) applyMatchMutation(
	ctx context.Context,
	tournamentID, matchID string,
	mutate func(m *domain.Match) error,
) (MatchUpdateOutput, error) {
	var out MatchUpdateOutput

	err := s.store.InTx(ctx, func(repo Repository) error {
		match, err := repo.GetMatchByID(ctx, matchID)
		if err != nil {
			return err
		}
		if match.TournamentID != tournamentID {
			return ErrNotFound
		}
		tournament, err := repo.GetTournamentByID(ctx, tournamentID)
		if err != nil {
			return err
		}

		if err := mutate(&match); err != nil {
			return err
		}
		if err := repo.UpdateMatch(ctx, match); err != nil {
			return err
		}

		out = MatchUpdateOutput{
			Match:              match,
			RatingChanges:      []domain.RatingChange{},
			TournamentStatus:   tournament.Status,
			TournamentWinnerID: tournament.WinnerID,
		}

		if match.Status != domain.StatusConfirmed || match.IsBye {
			return nil
		}

		if tournament.Format == domain.FormatSingleElimination && match.NextMatchID != "" {
			nextMatch, err := repo.GetMatchByID(ctx, match.NextMatchID)
			if err != nil {
				return err
			}
			advanced, err := domain.AdvanceWinner([]domain.Match{match, nextMatch}, match.ID)
			if err != nil {
				return err
			}
			if advanced != nil {
				if err := repo.UpdateMatch(ctx, *advanced); err != nil {
					return err
				}
				out.AdvancedMatch = advanced
			}
		}

		playerA, err := repo.GetPlayerByID(ctx, match.PlayerA)
		if err != nil {
			return err
		}
		playerB, err := repo.GetPlayerByID(ctx, match.PlayerB)
		if err != nil {
			return err
		}

		sportKey := NormalizeSport(tournament.Sport)
		ratingsA, err := repo.GetPlayerSportRatings(ctx, playerA.ID)
		if err != nil {
			return err
		}
		ratingsB, err := repo.GetPlayerSportRatings(ctx, playerB.ID)
		if err != nil {
			return err
		}
		sportEloA := effectiveSportElo(playerA, sportKey, ratingsA)
		sportEloB := effectiveSportElo(playerB, sportKey, ratingsB)

		now := s.now()
		outcomeA := domain.OutcomeFromScore(match.ScoreA, match.ScoreB)
		changeA, changeB, err := domain.CalculateElo(
			match.ID,
			playerA.ID,
			playerB.ID,
			sportEloA,
			sportEloB,
			outcomeA,
			tournament.KFactor,
			now,
		)
		if err != nil {
			return err
		}

		if err := repo.UpsertPlayerSportRating(ctx, SportRating{
			PlayerID:  playerA.ID,
			Sport:     sportKey,
			Elo:       changeA.RatingAfter,
			UpdatedAt: now,
		}); err != nil {
			return err
		}
		if err := repo.UpsertPlayerSportRating(ctx, SportRating{
			PlayerID:  playerB.ID,
			Sport:     sportKey,
			Elo:       changeB.RatingAfter,
			UpdatedAt: now,
		}); err != nil {
			return err
		}
		if err := repo.UpdatePlayerElo(ctx, playerA.ID, playerA.Elo+changeA.Delta); err != nil {
			return err
		}
		if err := repo.UpdatePlayerElo(ctx, playerB.ID, playerB.Elo+changeB.Delta); err != nil {
			return err
		}
		if err := repo.InsertRatingChange(ctx, tournament.ID, changeA); err != nil {
			return err
		}
		if err := repo.InsertRatingChange(ctx, tournament.ID, changeB); err != nil {
			return err
		}
		out.RatingChanges = []domain.RatingChange{changeA, changeB}

		status, winnerID, completed, err := s.checkCompletion(ctx, repo, tournament, match)
		if err != nil {
			return err
		}
		if completed {
			if err := repo.UpdateTournamentStatus(ctx, tournament.ID, status, winnerID); err != nil {
				return err
			}
			out.TournamentStatus = status
			out.TournamentWinnerID = winnerID
		}

		return nil
	})
	if err != nil {
		return MatchUpdateOutput{}, err
	}
	return out, nil
}

func (s *Service) checkCompletion(
	ctx context.Context,
	repo Repository,
	tournament Tournament,
	confirmedMatch domain.Match,
) (status, winnerID string, completed bool, err error) {
	if tournament.Format == domain.FormatSingleElimination {
		if confirmedMatch.NextMatchID == "" {
			return TournamentStatusCompleted, confirmedMatch.WinnerID, true, nil
		}
		return "", "", false, nil
	}

	matches, err := repo.ListMatchesByTournament(ctx, tournament.ID)
	if err != nil {
		return "", "", false, err
	}
	for _, m := range matches {
		if m.Status != domain.StatusConfirmed {
			return "", "", false, nil
		}
	}

	if tournament.Format == domain.FormatLeague {
		players, err := repo.ListTournamentPlayers(ctx, tournament.ID)
		if err != nil {
			return "", "", false, err
		}
		standings := domain.LeagueStandings(extractPlayerIDs(players), matches, domain.DefaultPointsConfig())
		if len(standings) > 0 {
			winnerID = standings[0].PlayerID
		}
	}

	return TournamentStatusCompleted, winnerID, true, nil
}

// NormalizeSport produces the canonical lowercase single-spaced key for a sport name.
func NormalizeSport(raw string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(raw)), " "))
}

func effectiveSportElo(player Player, sportKey string, ratings []SportRating) int {
	for _, r := range ratings {
		if r.Sport == sportKey {
			return r.Elo
		}
	}
	if len(ratings) == 0 {
		return player.Elo
	}
	return domain.DefaultRating
}

func (s *Service) applySportRatings(ctx context.Context, players []Player, sportKey string) error {
	if sportKey == "" {
		return nil
	}
	for i := range players {
		ratings, err := s.store.GetPlayerSportRatings(ctx, players[i].ID)
		if err != nil {
			return err
		}
		players[i].Elo = effectiveSportElo(players[i], sportKey, ratings)
	}
	return nil
}

func filterHistoryBySport(history []RatingHistoryEntry, sportKey string) []RatingHistoryEntry {
	out := []RatingHistoryEntry{}
	for _, entry := range history {
		if NormalizeSport(entry.Sport) == sportKey {
			out = append(out, entry)
		}
	}
	return out
}

func accumulatePlayerStats(history []RatingHistoryEntry) map[string]PlayerStats {
	acc := make(map[string]*PlayerStats)
	for _, entry := range history {
		st, ok := acc[entry.PlayerID]
		if !ok {
			st = &PlayerStats{}
			acc[entry.PlayerID] = st
		}
		recordOutcome(st, entry.Outcome)
	}
	out := make(map[string]PlayerStats, len(acc))
	for k, st := range acc {
		finalizeStats(st)
		out[k] = *st
	}
	return out
}

func buildSportRatingSummaries(ratings []SportRating, history []RatingHistoryEntry) []SportRatingSummary {
	bySport := make(map[string]*PlayerStats, len(ratings))
	for _, entry := range history {
		key := NormalizeSport(entry.Sport)
		st, ok := bySport[key]
		if !ok {
			st = &PlayerStats{}
			bySport[key] = st
		}
		recordOutcome(st, entry.Outcome)
	}

	summaries := make([]SportRatingSummary, len(ratings))
	for i, r := range ratings {
		var st PlayerStats
		if existing, ok := bySport[r.Sport]; ok {
			finalizeStats(existing)
			st = *existing
		}
		summaries[i] = SportRatingSummary{
			Sport: r.Sport,
			Elo:   r.Elo,
			Stats: st,
		}
	}
	slices.SortFunc(summaries, func(a, b SportRatingSummary) int {
		if c := cmp.Compare(b.Elo, a.Elo); c != 0 {
			return c
		}
		return cmp.Compare(a.Sport, b.Sport)
	})
	return summaries
}

func recordOutcome(st *PlayerStats, outcome domain.Outcome) {
	st.Played++
	switch outcome {
	case domain.OutcomeWin:
		st.Wins++
	case domain.OutcomeDraw:
		st.Draws++
	case domain.OutcomeLoss:
		st.Losses++
	}
}

func finalizeStats(st *PlayerStats) {
	if st.Played > 0 {
		st.WinRate = float64(st.Wins) / float64(st.Played)
	}
}

func normalizeHandle(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

func sortPlayersByElo(players []Player) {
	slices.SortFunc(players, func(a, b Player) int {
		if c := cmp.Compare(b.Elo, a.Elo); c != 0 {
			return c
		}
		return cmp.Compare(a.Handle, b.Handle)
	})
}

func extractPlayerIDs(players []Player) []string {
	ids := make([]string, len(players))
	for i, p := range players {
		ids[i] = p.ID
	}
	return ids
}

func buildLeaderboard(players []Player, history []RatingHistoryEntry) []LeaderboardEntry {
	statsByPlayer := accumulatePlayerStats(history)

	sorted := slices.Clone(players)
	sortPlayersByElo(sorted)

	board := make([]LeaderboardEntry, len(sorted))
	for i, p := range sorted {
		board[i] = LeaderboardEntry{
			Rank:   i + 1,
			Player: p,
			Stats:  statsByPlayer[p.ID],
		}
	}
	return board
}

func buildTournamentDetail(t Tournament, players []Player, matches []domain.Match) TournamentDetail {
	if players == nil {
		players = []Player{}
	}
	if matches == nil {
		matches = []domain.Match{}
	}

	detail := TournamentDetail{
		Tournament:     t,
		Players:        players,
		Matches:        matches,
		Standings:      []domain.Standing{},
		GroupStandings: map[string][]domain.Standing{},
	}

	switch t.Format {
	case domain.FormatLeague:
		detail.Standings = domain.LeagueStandings(extractPlayerIDs(players), matches, domain.DefaultPointsConfig())
	case domain.FormatGroups:
		byGroup := make(map[string][]domain.Match)
		for _, m := range matches {
			byGroup[m.Group] = append(byGroup[m.Group], m)
		}
		for group, gMatches := range byGroup {
			groupPlayers := collectMatchPlayers(gMatches)
			detail.GroupStandings[group] = domain.LeagueStandings(groupPlayers, gMatches, domain.DefaultPointsConfig())
		}
	}

	return detail
}

func collectMatchPlayers(matches []domain.Match) []string {
	seen := make(map[string]struct{})
	var players []string
	for _, m := range matches {
		for _, id := range []string{m.PlayerA, m.PlayerB} {
			if id == "" {
				continue
			}
			if _, ok := seen[id]; !ok {
				seen[id] = struct{}{}
				players = append(players, id)
			}
		}
	}
	return players
}
