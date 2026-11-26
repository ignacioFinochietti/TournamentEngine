package httpapi

import (
	"net/http"
	"time"

	"tournament-engine/domain"
	"tournament-engine/internal/app"
)

type createPlayerRequest struct {
	Handle     string `json:"handle"`
	Name       string `json:"name"`
	InitialElo int    `json:"initial_elo"`
}

type createTournamentRequest struct {
	Name      string        `json:"name"`
	Sport     string        `json:"sport"`
	Format    domain.Format `json:"format"`
	PlayerIDs []string      `json:"player_ids"`
	NumGroups int           `json:"num_groups"`
	KFactor   float64       `json:"k_factor"`
	SeedByElo bool          `json:"seed_by_elo"`
}

type reportMatchRequest struct {
	ReporterID string `json:"reporter_id"`
	ScoreA     int    `json:"score_a"`
	ScoreB     int    `json:"score_b"`
}

type resolveDisputeRequest struct {
	ScoreA int `json:"score_a"`
	ScoreB int `json:"score_b"`
}

type playerDTO struct {
	ID        string    `json:"id"`
	Handle    string    `json:"handle"`
	Name      string    `json:"name"`
	Elo       int       `json:"elo"`
	CreatedAt time.Time `json:"created_at"`
}

type playerStatsDTO struct {
	Played  int     `json:"played"`
	Wins    int     `json:"wins"`
	Draws   int     `json:"draws"`
	Losses  int     `json:"losses"`
	WinRate float64 `json:"win_rate"`
}

type leaderboardEntryDTO struct {
	Rank   int            `json:"rank"`
	Player playerDTO      `json:"player"`
	Stats  playerStatsDTO `json:"stats"`
}

type ratingChangeDTO struct {
	PlayerID     string    `json:"player_id"`
	OpponentID   string    `json:"opponent_id"`
	MatchID      string    `json:"match_id"`
	RatingBefore int       `json:"rating_before"`
	RatingAfter  int       `json:"rating_after"`
	Delta        int       `json:"delta"`
	Outcome      string    `json:"outcome"`
	RecordedAt   time.Time `json:"recorded_at"`
}

type ratingHistoryEntryDTO struct {
	ID           int64     `json:"id"`
	TournamentID string    `json:"tournament_id"`
	Sport        string    `json:"sport"`
	PlayerID     string    `json:"player_id"`
	OpponentID   string    `json:"opponent_id"`
	MatchID      string    `json:"match_id"`
	RatingBefore int       `json:"rating_before"`
	RatingAfter  int       `json:"rating_after"`
	Delta        int       `json:"delta"`
	Outcome      string    `json:"outcome"`
	RecordedAt   time.Time `json:"recorded_at"`
}

type sportRatingSummaryDTO struct {
	Sport string         `json:"sport"`
	Elo   int            `json:"elo"`
	Stats playerStatsDTO `json:"stats"`
}

type playerProfileDTO struct {
	Rank          int                     `json:"rank"`
	Player        playerDTO               `json:"player"`
	Stats         playerStatsDTO          `json:"stats"`
	SportRatings  []sportRatingSummaryDTO `json:"sport_ratings"`
	RatingHistory []ratingHistoryEntryDTO `json:"rating_history"`
}

type tournamentDTO struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Sport     string    `json:"sport"`
	Format    string    `json:"format"`
	NumGroups int       `json:"num_groups"`
	KFactor   float64   `json:"k_factor"`
	Status    string    `json:"status"`
	WinnerID  string    `json:"winner_id"`
	CreatedAt time.Time `json:"created_at"`
}

type matchDTO struct {
	ID             string `json:"id"`
	TournamentID   string `json:"tournament_id"`
	Group          string `json:"group"`
	Round          int    `json:"round"`
	Position       int    `json:"position"`
	PlayerA        string `json:"player_a"`
	PlayerB        string `json:"player_b"`
	AllowDraws     bool   `json:"allow_draws"`
	IsBye          bool   `json:"is_bye"`
	Status         string `json:"status"`
	ScoreA         int    `json:"score_a"`
	ScoreB         int    `json:"score_b"`
	WinnerID       string `json:"winner_id"`
	ReportedBy     string `json:"reported_by"`
	ReportedScoreA int    `json:"reported_score_a"`
	ReportedScoreB int    `json:"reported_score_b"`
	DisputedBy     string `json:"disputed_by"`
	DisputedScoreA int    `json:"disputed_score_a"`
	DisputedScoreB int    `json:"disputed_score_b"`
	NextMatchID    string `json:"next_match_id"`
	NextMatchSlot  string `json:"next_match_slot"`
}

type standingDTO struct {
	PlayerID     string `json:"player_id"`
	Group        string `json:"group"`
	Played       int    `json:"played"`
	Wins         int    `json:"wins"`
	Draws        int    `json:"draws"`
	Losses       int    `json:"losses"`
	ScoreFor     int    `json:"score_for"`
	ScoreAgainst int    `json:"score_against"`
	ScoreDiff    int    `json:"score_diff"`
	Points       int    `json:"points"`
}

type tournamentDetailDTO struct {
	Tournament     tournamentDTO            `json:"tournament"`
	Players        []playerDTO              `json:"players"`
	Matches        []matchDTO               `json:"matches"`
	Standings      []standingDTO            `json:"standings"`
	GroupStandings map[string][]standingDTO `json:"group_standings"`
}

type matchUpdateOutputDTO struct {
	Match              matchDTO          `json:"match"`
	AdvancedMatch      *matchDTO         `json:"advanced_match"`
	RatingChanges      []ratingChangeDTO `json:"rating_changes"`
	TournamentStatus   string            `json:"tournament_status"`
	TournamentWinnerID string            `json:"tournament_winner_id"`
}

func (s *server) handleCreatePlayer(w http.ResponseWriter, r *http.Request) {
	var req createPlayerRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	p, err := s.svc.CreatePlayer(r.Context(), app.CreatePlayerInput{
		Handle:     req.Handle,
		Name:       req.Name,
		InitialElo: req.InitialElo,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toPlayerDTO(p))
}

func (s *server) handleListPlayers(w http.ResponseWriter, r *http.Request) {
	players, err := s.svc.ListPlayers(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	dtos := make([]playerDTO, len(players))
	for i, p := range players {
		dtos[i] = toPlayerDTO(p)
	}
	writeJSON(w, http.StatusOK, map[string]any{"players": dtos})
}

func (s *server) handleGetPlayer(w http.ResponseWriter, r *http.Request) {
	p, err := s.svc.GetPlayer(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toPlayerDTO(p))
}

func (s *server) handleGetPublicProfile(w http.ResponseWriter, r *http.Request) {
	sport := r.URL.Query().Get("sport")
	profile, err := s.svc.GetPublicProfileByHandleForSport(r.Context(), r.PathValue("handle"), sport)
	if err != nil {
		writeError(w, err)
		return
	}
	sportRatings := make([]sportRatingSummaryDTO, len(profile.SportRatings))
	for i, sr := range profile.SportRatings {
		sportRatings[i] = sportRatingSummaryDTO{
			Sport: sr.Sport,
			Elo:   sr.Elo,
			Stats: toPlayerStatsDTO(sr.Stats),
		}
	}
	history := make([]ratingHistoryEntryDTO, len(profile.RatingHistory))
	for i, h := range profile.RatingHistory {
		history[i] = ratingHistoryEntryDTO{
			ID:           h.ID,
			TournamentID: h.TournamentID,
			Sport:        h.Sport,
			PlayerID:     h.PlayerID,
			OpponentID:   h.OpponentID,
			MatchID:      h.MatchID,
			RatingBefore: h.RatingBefore,
			RatingAfter:  h.RatingAfter,
			Delta:        h.Delta,
			Outcome:      string(h.Outcome),
			RecordedAt:   h.RecordedAt,
		}
	}
	writeJSON(w, http.StatusOK, playerProfileDTO{
		Rank:          profile.Rank,
		Player:        toPlayerDTO(profile.Player),
		Stats:         toPlayerStatsDTO(profile.Stats),
		SportRatings:  sportRatings,
		RatingHistory: history,
	})
}

func (s *server) handleGetLeaderboard(w http.ResponseWriter, r *http.Request) {
	board, err := s.svc.GetLeaderboardBySport(r.Context(), r.URL.Query().Get("sport"))
	if err != nil {
		writeError(w, err)
		return
	}
	entries := make([]leaderboardEntryDTO, len(board))
	for i, entry := range board {
		entries[i] = leaderboardEntryDTO{
			Rank:   entry.Rank,
			Player: toPlayerDTO(entry.Player),
			Stats:  toPlayerStatsDTO(entry.Stats),
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": entries})
}

func (s *server) handleListSports(w http.ResponseWriter, r *http.Request) {
	sports, err := s.svc.ListSports(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	if sports == nil {
		sports = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"sports": sports})
}

func (s *server) handleCreateTournament(w http.ResponseWriter, r *http.Request) {
	var req createTournamentRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	detail, err := s.svc.CreateTournament(r.Context(), app.CreateTournamentInput{
		Name:      req.Name,
		Sport:     req.Sport,
		Format:    req.Format,
		PlayerIDs: req.PlayerIDs,
		NumGroups: req.NumGroups,
		KFactor:   req.KFactor,
		SeedByElo: req.SeedByElo,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toTournamentDetailDTO(detail))
}

func (s *server) handleListTournaments(w http.ResponseWriter, r *http.Request) {
	tournaments, err := s.svc.ListTournaments(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	dtos := make([]tournamentDTO, len(tournaments))
	for i, t := range tournaments {
		dtos[i] = toTournamentDTO(t)
	}
	writeJSON(w, http.StatusOK, map[string]any{"tournaments": dtos})
}

func (s *server) handleGetTournamentDetail(w http.ResponseWriter, r *http.Request) {
	detail, err := s.svc.GetTournamentDetail(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toTournamentDetailDTO(detail))
}

func (s *server) handleReportMatch(w http.ResponseWriter, r *http.Request) {
	var req reportMatchRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	out, err := s.svc.ReportMatchResult(r.Context(), app.ReportMatchInput{
		TournamentID: r.PathValue("id"),
		MatchID:      r.PathValue("matchId"),
		ReporterID:   req.ReporterID,
		ScoreA:       req.ScoreA,
		ScoreB:       req.ScoreB,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toMatchUpdateOutputDTO(out))
}

func (s *server) handleResolveDispute(w http.ResponseWriter, r *http.Request) {
	var req resolveDisputeRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	out, err := s.svc.ResolveMatchDispute(r.Context(), app.ResolveDisputeInput{
		TournamentID: r.PathValue("id"),
		MatchID:      r.PathValue("matchId"),
		ScoreA:       req.ScoreA,
		ScoreB:       req.ScoreB,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toMatchUpdateOutputDTO(out))
}

func toPlayerDTO(p app.Player) playerDTO {
	return playerDTO{
		ID:        p.ID,
		Handle:    p.Handle,
		Name:      p.Name,
		Elo:       p.Elo,
		CreatedAt: p.CreatedAt,
	}
}

func toPlayerStatsDTO(s app.PlayerStats) playerStatsDTO {
	return playerStatsDTO{
		Played:  s.Played,
		Wins:    s.Wins,
		Draws:   s.Draws,
		Losses:  s.Losses,
		WinRate: s.WinRate,
	}
}

func toTournamentDTO(t app.Tournament) tournamentDTO {
	return tournamentDTO{
		ID:        t.ID,
		Name:      t.Name,
		Sport:     t.Sport,
		Format:    string(t.Format),
		NumGroups: t.NumGroups,
		KFactor:   t.KFactor,
		Status:    t.Status,
		WinnerID:  t.WinnerID,
		CreatedAt: t.CreatedAt,
	}
}

func toMatchDTO(m domain.Match) matchDTO {
	return matchDTO{
		ID:             m.ID,
		TournamentID:   m.TournamentID,
		Group:          m.Group,
		Round:          m.Round,
		Position:       m.Position,
		PlayerA:        m.PlayerA,
		PlayerB:        m.PlayerB,
		AllowDraws:     m.AllowDraws,
		IsBye:          m.IsBye,
		Status:         string(m.Status),
		ScoreA:         m.ScoreA,
		ScoreB:         m.ScoreB,
		WinnerID:       m.WinnerID,
		ReportedBy:     m.ReportedBy,
		ReportedScoreA: m.ReportedScoreA,
		ReportedScoreB: m.ReportedScoreB,
		DisputedBy:     m.DisputedBy,
		DisputedScoreA: m.DisputedScoreA,
		DisputedScoreB: m.DisputedScoreB,
		NextMatchID:    m.NextMatchID,
		NextMatchSlot:  string(m.NextMatchSlot),
	}
}

func toStandingsDTO(items []domain.Standing) []standingDTO {
	out := make([]standingDTO, len(items))
	for i, st := range items {
		out[i] = standingDTO{
			PlayerID:     st.PlayerID,
			Group:        st.Group,
			Played:       st.Played,
			Wins:         st.Wins,
			Draws:        st.Draws,
			Losses:       st.Losses,
			ScoreFor:     st.ScoreFor,
			ScoreAgainst: st.ScoreAgainst,
			ScoreDiff:    st.ScoreDiff,
			Points:       st.Points,
		}
	}
	return out
}

func toTournamentDetailDTO(d app.TournamentDetail) tournamentDetailDTO {
	players := make([]playerDTO, len(d.Players))
	for i, p := range d.Players {
		players[i] = toPlayerDTO(p)
	}
	matches := make([]matchDTO, len(d.Matches))
	for i, m := range d.Matches {
		matches[i] = toMatchDTO(m)
	}
	groupStandings := make(map[string][]standingDTO, len(d.GroupStandings))
	for group, st := range d.GroupStandings {
		groupStandings[group] = toStandingsDTO(st)
	}
	return tournamentDetailDTO{
		Tournament:     toTournamentDTO(d.Tournament),
		Players:        players,
		Matches:        matches,
		Standings:      toStandingsDTO(d.Standings),
		GroupStandings: groupStandings,
	}
}

func toMatchUpdateOutputDTO(out app.MatchUpdateOutput) matchUpdateOutputDTO {
	var advanced *matchDTO
	if out.AdvancedMatch != nil {
		dto := toMatchDTO(*out.AdvancedMatch)
		advanced = &dto
	}
	changes := make([]ratingChangeDTO, len(out.RatingChanges))
	for i, c := range out.RatingChanges {
		changes[i] = ratingChangeDTO{
			PlayerID:     c.PlayerID,
			OpponentID:   c.OpponentID,
			MatchID:      c.MatchID,
			RatingBefore: c.RatingBefore,
			RatingAfter:  c.RatingAfter,
			Delta:        c.Delta,
			Outcome:      string(c.Outcome),
			RecordedAt:   c.RecordedAt,
		}
	}
	return matchUpdateOutputDTO{
		Match:              toMatchDTO(out.Match),
		AdvancedMatch:      advanced,
		RatingChanges:      changes,
		TournamentStatus:   out.TournamentStatus,
		TournamentWinnerID: out.TournamentWinnerID,
	}
}
