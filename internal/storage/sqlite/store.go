// Package sqlite implements app.Store using pure-Go SQLite with single-writer
// serializable transactions.
package sqlite

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"tournament-engine/domain"
	"tournament-engine/internal/app"
)

//go:embed schema.sql
var schemaSQL string

type querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Store implements app.Store over a SQLite database connection.
type Store struct {
	*repo
	db *sql.DB
}

type repo struct {
	q querier
}

// Open connects to the SQLite database at dsn, configures pragmas, and applies the schema.
func Open(dsn string) (*Store, error) {
	if strings.TrimSpace(dsn) == "" {
		return nil, fmt.Errorf("%w: sqlite dsn cannot be empty", app.ErrInvalidInput)
	}

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	// shortcut: single SQLite connection avoids SQLITE_BUSY in MVP; switch to pgxpool when moving to Postgres
	db.SetMaxOpenConns(1)

	pragmas := []string{
		"PRAGMA foreign_keys = ON;",
		"PRAGMA busy_timeout = 5000;",
	}
	if dsn != ":memory:" && !strings.Contains(dsn, "mode=memory") {
		pragmas = append(pragmas, "PRAGMA journal_mode = WAL;")
	}
	for _, stmt := range pragmas {
		if _, err := db.Exec(stmt); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("apply pragma %q: %w", stmt, err)
		}
	}

	if _, err := db.Exec(schemaSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}
	if err := ensureTournamentColumns(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate tournaments columns: %w", err)
	}

	return &Store{
		repo: &repo{q: db},
		db:   db,
	}, nil
}

func ensureTournamentColumns(db *sql.DB) error {
	rows, err := db.Query(`PRAGMA table_info(tournaments)`)
	if err != nil {
		return err
	}
	cols := make(map[string]bool)
	for rows.Next() {
		var (
			cid        int
			name, typ  string
			notNull    int
			dflt       sql.NullString
			pk         int
		)
		if err := rows.Scan(&cid, &name, &typ, &notNull, &dflt, &pk); err != nil {
			_ = rows.Close()
			return err
		}
		cols[name] = true
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()

	if !cols["participant_type"] {
		if _, err := db.Exec(`ALTER TABLE tournaments ADD COLUMN participant_type TEXT NOT NULL DEFAULT 'individual'`); err != nil {
			return err
		}
	}
	if !cols["update_member_elo"] {
		if _, err := db.Exec(`ALTER TABLE tournaments ADD COLUMN update_member_elo INTEGER NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}
	return nil
}

// Close closes the underlying SQLite connection pool.
func (s *Store) Close() error {
	return s.db.Close()
}

// InTx executes fn within an atomic SQL transaction, rolling back on error.
func (s *Store) InTx(ctx context.Context, fn func(app.Repository) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	if err := fn(&repo{q: tx}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

func (r *repo) CreatePlayer(ctx context.Context, p app.Player) error {
	_, err := r.q.ExecContext(
		ctx,
		`INSERT INTO players (id, handle, name, elo, created_at) VALUES (?, ?, ?, ?, ?)`,
		p.ID, p.Handle, p.Name, p.Elo, formatTime(p.CreatedAt),
	)
	if err != nil {
		return mapSQLiteErr(err)
	}
	return nil
}

func (r *repo) GetPlayerByID(ctx context.Context, id string) (app.Player, error) {
	row := r.q.QueryRowContext(
		ctx,
		`SELECT id, handle, name, elo, created_at FROM players WHERE id = ?`,
		id,
	)
	return scanPlayer(row)
}

func (r *repo) GetPlayerByHandle(ctx context.Context, handle string) (app.Player, error) {
	row := r.q.QueryRowContext(
		ctx,
		`SELECT id, handle, name, elo, created_at FROM players WHERE handle = ?`,
		handle,
	)
	return scanPlayer(row)
}

func (r *repo) ListPlayers(ctx context.Context) ([]app.Player, error) {
	rows, err := r.q.QueryContext(
		ctx,
		`SELECT id, handle, name, elo, created_at FROM players ORDER BY elo DESC, handle ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	players := []app.Player{}
	for rows.Next() {
		p, err := scanPlayer(rows)
		if err != nil {
			return nil, err
		}
		players = append(players, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return players, nil
}

func (r *repo) UpdatePlayerElo(ctx context.Context, playerID string, newElo int) error {
	res, err := r.q.ExecContext(ctx, `UPDATE players SET elo = ? WHERE id = ?`, newElo, playerID)
	if err != nil {
		return err
	}
	return requireUpdatedRow(res)
}

func (r *repo) GetPlayerSportRatings(ctx context.Context, playerID string) ([]app.SportRating, error) {
	return r.listSportRatings(
		ctx,
		`SELECT player_id, sport, elo, updated_at
		 FROM player_sport_ratings WHERE player_id = ? ORDER BY elo DESC, sport ASC`,
		playerID,
	)
}

func (r *repo) ListSportRatingsBySport(ctx context.Context, sport string) ([]app.SportRating, error) {
	return r.listSportRatings(
		ctx,
		`SELECT player_id, sport, elo, updated_at
		 FROM player_sport_ratings WHERE sport = ? ORDER BY elo DESC, player_id ASC`,
		sport,
	)
}

func (r *repo) listSportRatings(ctx context.Context, query string, args ...any) ([]app.SportRating, error) {
	rows, err := r.q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	ratings := []app.SportRating{}
	for rows.Next() {
		var (
			sr      app.SportRating
			updated string
		)
		if err := rows.Scan(&sr.PlayerID, &sr.Sport, &sr.Elo, &updated); err != nil {
			return nil, err
		}
		ts, err := parseTime(updated)
		if err != nil {
			return nil, err
		}
		sr.UpdatedAt = ts
		ratings = append(ratings, sr)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return ratings, nil
}

func (r *repo) UpsertPlayerSportRating(ctx context.Context, rating app.SportRating) error {
	_, err := r.q.ExecContext(
		ctx,
		`INSERT INTO player_sport_ratings (player_id, sport, elo, updated_at)
		 VALUES (?, ?, ?, ?)
		 ON CONFLICT(player_id, sport) DO UPDATE SET
		     elo = excluded.elo,
		     updated_at = excluded.updated_at`,
		rating.PlayerID, rating.Sport, rating.Elo, formatTime(rating.UpdatedAt),
	)
	if err != nil {
		return mapSQLiteErr(err)
	}
	return nil
}

func (r *repo) ListDistinctSports(ctx context.Context) ([]string, error) {
	rows, err := r.q.QueryContext(
		ctx,
		`SELECT DISTINCT sport FROM player_sport_ratings
		 UNION
		 SELECT DISTINCT sport FROM tournaments`,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	seen := make(map[string]struct{})
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		if norm := app.NormalizeSport(raw); norm != "" {
			seen[norm] = struct{}{}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	sports := make([]string, 0, len(seen))
	for sport := range seen {
		sports = append(sports, sport)
	}
	slices.Sort(sports)
	return sports, nil
}

func (r *repo) CreateTeam(ctx context.Context, team app.Team, memberIDs []string) error {
	if _, err := r.q.ExecContext(
		ctx,
		`INSERT INTO teams (id, name, created_at) VALUES (?, ?, ?)`,
		team.ID, team.Name, formatTime(team.CreatedAt),
	); err != nil {
		return mapSQLiteErr(err)
	}
	for idx, pid := range memberIDs {
		if _, err := r.q.ExecContext(
			ctx,
			`INSERT INTO team_members (team_id, player_id, position) VALUES (?, ?, ?)`,
			team.ID, pid, idx+1,
		); err != nil {
			return mapSQLiteErr(err)
		}
	}
	return nil
}

func (r *repo) GetTeamByID(ctx context.Context, id string) (app.Team, error) {
	var (
		team    app.Team
		created string
	)
	row := r.q.QueryRowContext(
		ctx,
		`SELECT id, name, created_at FROM teams WHERE id = ?`,
		id,
	)
	if err := row.Scan(&team.ID, &team.Name, &created); err != nil {
		return app.Team{}, mapSQLiteErr(err)
	}
	ts, err := parseTime(created)
	if err != nil {
		return app.Team{}, err
	}
	team.CreatedAt = ts
	members, err := r.listTeamMembers(ctx, team.ID)
	if err != nil {
		return app.Team{}, err
	}
	team.Members = members
	return team, nil
}

func (r *repo) ListTeams(ctx context.Context) ([]app.Team, error) {
	rows, err := r.q.QueryContext(ctx, `SELECT id, name, created_at FROM teams ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	teams := []app.Team{}
	for rows.Next() {
		var (
			t       app.Team
			created string
		)
		if err := rows.Scan(&t.ID, &t.Name, &created); err != nil {
			return nil, err
		}
		ts, err := parseTime(created)
		if err != nil {
			return nil, err
		}
		t.CreatedAt = ts
		teams = append(teams, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range teams {
		members, err := r.listTeamMembers(ctx, teams[i].ID)
		if err != nil {
			return nil, err
		}
		teams[i].Members = members
	}
	return teams, nil
}

func (r *repo) listTeamMembers(ctx context.Context, teamID string) ([]app.Player, error) {
	rows, err := r.q.QueryContext(
		ctx,
		`SELECT p.id, p.handle, p.name, p.elo, p.created_at
		 FROM players p
		 JOIN team_members tm ON tm.player_id = p.id
		 WHERE tm.team_id = ?
		 ORDER BY tm.position ASC`,
		teamID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	members := []app.Player{}
	for rows.Next() {
		p, err := scanPlayer(rows)
		if err != nil {
			return nil, err
		}
		members = append(members, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return members, nil
}

func (r *repo) GetTeamSportRating(ctx context.Context, teamID, sport string) (app.TeamSportRating, bool, error) {
	var (
		sr      app.TeamSportRating
		updated string
	)
	row := r.q.QueryRowContext(
		ctx,
		`SELECT team_id, sport, elo, updated_at FROM team_sport_ratings WHERE team_id = ? AND sport = ?`,
		teamID, sport,
	)
	if err := row.Scan(&sr.TeamID, &sr.Sport, &sr.Elo, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return app.TeamSportRating{}, false, nil
		}
		return app.TeamSportRating{}, false, err
	}
	ts, err := parseTime(updated)
	if err != nil {
		return app.TeamSportRating{}, false, err
	}
	sr.UpdatedAt = ts
	return sr, true, nil
}

func (r *repo) UpsertTeamSportRating(ctx context.Context, rating app.TeamSportRating) error {
	_, err := r.q.ExecContext(
		ctx,
		`INSERT INTO team_sport_ratings (team_id, sport, elo, updated_at)
		 VALUES (?, ?, ?, ?)
		 ON CONFLICT(team_id, sport) DO UPDATE SET
		     elo = excluded.elo,
		     updated_at = excluded.updated_at`,
		rating.TeamID, rating.Sport, rating.Elo, formatTime(rating.UpdatedAt),
	)
	if err != nil {
		return mapSQLiteErr(err)
	}
	return nil
}

func (r *repo) CreateTournament(ctx context.Context, t app.Tournament, playerIDs []string, matches []domain.Match) error {
	return r.insertTournament(ctx, t, false, playerIDs, matches)
}

func (r *repo) CreateTeamTournament(ctx context.Context, t app.Tournament, teamIDs []string, matches []domain.Match) error {
	return r.insertTournament(ctx, t, true, teamIDs, matches)
}

func (r *repo) insertTournament(ctx context.Context, t app.Tournament, isTeam bool, participantIDs []string, matches []domain.Match) error {
	participantType := t.ParticipantType
	if participantType == "" {
		participantType = app.ParticipantTypeIndividual
	}
	if _, err := r.q.ExecContext(
		ctx,
		`INSERT INTO tournaments (
			id, name, sport, format, participant_type, update_member_elo,
			num_groups, k_factor, status, winner_id, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.ID, t.Name, t.Sport, string(t.Format), participantType, boolToInt(t.UpdateMemberElo),
		t.NumGroups, t.KFactor, t.Status, t.WinnerID, formatTime(t.CreatedAt),
	); err != nil {
		return mapSQLiteErr(err)
	}

	seedQuery := `INSERT INTO tournament_players (tournament_id, player_id, seed) VALUES (?, ?, ?)`
	if isTeam {
		seedQuery = `INSERT INTO tournament_teams (tournament_id, team_id, seed) VALUES (?, ?, ?)`
	}
	for idx, pid := range participantIDs {
		if _, err := r.q.ExecContext(ctx, seedQuery, t.ID, pid, idx+1); err != nil {
			return mapSQLiteErr(err)
		}
	}

	for _, m := range matches {
		if _, err := r.q.ExecContext(
			ctx,
			`INSERT INTO matches (
				id, tournament_id, group_name, round, position,
				player_a, player_b, allow_draws, is_bye, status,
				score_a, score_b, winner_id,
				reported_by, reported_score_a, reported_score_b,
				disputed_by, disputed_score_a, disputed_score_b,
				next_match_id, next_match_slot
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			m.ID, m.TournamentID, m.Group, m.Round, m.Position,
			m.PlayerA, m.PlayerB, boolToInt(m.AllowDraws), boolToInt(m.IsBye), string(m.Status),
			m.ScoreA, m.ScoreB, m.WinnerID,
			m.ReportedBy, m.ReportedScoreA, m.ReportedScoreB,
			m.DisputedBy, m.DisputedScoreA, m.DisputedScoreB,
			m.NextMatchID, string(m.NextMatchSlot),
		); err != nil {
			return mapSQLiteErr(err)
		}
	}
	return nil
}

func (r *repo) GetTournamentByID(ctx context.Context, id string) (app.Tournament, error) {
	row := r.q.QueryRowContext(
		ctx,
		`SELECT id, name, sport, format, participant_type, update_member_elo, num_groups, k_factor, status, winner_id, created_at
		 FROM tournaments WHERE id = ?`,
		id,
	)
	return scanTournament(row)
}

func (r *repo) ListTournaments(ctx context.Context) ([]app.Tournament, error) {
	rows, err := r.q.QueryContext(
		ctx,
		`SELECT id, name, sport, format, participant_type, update_member_elo, num_groups, k_factor, status, winner_id, created_at
		 FROM tournaments ORDER BY created_at DESC, id DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	tournaments := []app.Tournament{}
	for rows.Next() {
		t, err := scanTournament(rows)
		if err != nil {
			return nil, err
		}
		tournaments = append(tournaments, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tournaments, nil
}

func (r *repo) ListTournamentTeams(ctx context.Context, tournamentID string) ([]app.Team, error) {
	rows, err := r.q.QueryContext(
		ctx,
		`SELECT tm.id, tm.name, tm.created_at
		 FROM teams tm
		 JOIN tournament_teams tt ON tt.team_id = tm.id
		 WHERE tt.tournament_id = ?
		 ORDER BY tt.seed ASC`,
		tournamentID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	teams := []app.Team{}
	for rows.Next() {
		var (
			t       app.Team
			created string
		)
		if err := rows.Scan(&t.ID, &t.Name, &created); err != nil {
			return nil, err
		}
		ts, err := parseTime(created)
		if err != nil {
			return nil, err
		}
		t.CreatedAt = ts
		teams = append(teams, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range teams {
		members, err := r.listTeamMembers(ctx, teams[i].ID)
		if err != nil {
			return nil, err
		}
		teams[i].Members = members
	}
	return teams, nil
}

func (r *repo) UpdateTournamentStatus(ctx context.Context, tournamentID, status, winnerID string) error {
	res, err := r.q.ExecContext(
		ctx,
		`UPDATE tournaments SET status = ?, winner_id = ? WHERE id = ?`,
		status, winnerID, tournamentID,
	)
	if err != nil {
		return err
	}
	return requireUpdatedRow(res)
}

func (r *repo) ListTournamentPlayers(ctx context.Context, tournamentID string) ([]app.Player, error) {
	rows, err := r.q.QueryContext(
		ctx,
		`SELECT p.id, p.handle, p.name, p.elo, p.created_at
		 FROM players p
		 JOIN tournament_players tp ON tp.player_id = p.id
		 WHERE tp.tournament_id = ?
		 ORDER BY tp.seed ASC`,
		tournamentID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	players := []app.Player{}
	for rows.Next() {
		p, err := scanPlayer(rows)
		if err != nil {
			return nil, err
		}
		players = append(players, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return players, nil
}

const matchSelectCols = `
	id, tournament_id, group_name, round, position,
	player_a, player_b, allow_draws, is_bye, status,
	score_a, score_b, winner_id,
	reported_by, reported_score_a, reported_score_b,
	disputed_by, disputed_score_a, disputed_score_b,
	next_match_id, next_match_slot
`

func (r *repo) GetMatchByID(ctx context.Context, matchID string) (domain.Match, error) {
	row := r.q.QueryRowContext(
		ctx,
		`SELECT `+matchSelectCols+` FROM matches WHERE id = ?`,
		matchID,
	)
	return scanMatch(row)
}

func (r *repo) ListMatchesByTournament(ctx context.Context, tournamentID string) ([]domain.Match, error) {
	rows, err := r.q.QueryContext(
		ctx,
		`SELECT `+matchSelectCols+` FROM matches WHERE tournament_id = ? ORDER BY group_name ASC, round ASC, position ASC`,
		tournamentID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	matches := []domain.Match{}
	for rows.Next() {
		m, err := scanMatch(rows)
		if err != nil {
			return nil, err
		}
		matches = append(matches, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return matches, nil
}

func (r *repo) UpdateMatch(ctx context.Context, m domain.Match) error {
	res, err := r.q.ExecContext(
		ctx,
		`UPDATE matches SET
			player_a = ?, player_b = ?, status = ?,
			score_a = ?, score_b = ?, winner_id = ?,
			reported_by = ?, reported_score_a = ?, reported_score_b = ?,
			disputed_by = ?, disputed_score_a = ?, disputed_score_b = ?
		 WHERE id = ?`,
		m.PlayerA, m.PlayerB, string(m.Status),
		m.ScoreA, m.ScoreB, m.WinnerID,
		m.ReportedBy, m.ReportedScoreA, m.ReportedScoreB,
		m.DisputedBy, m.DisputedScoreA, m.DisputedScoreB,
		m.ID,
	)
	if err != nil {
		return err
	}
	return requireUpdatedRow(res)
}

func (r *repo) InsertRatingChange(ctx context.Context, tournamentID string, change domain.RatingChange) error {
	_, err := r.q.ExecContext(
		ctx,
		`INSERT INTO rating_history (
			tournament_id, match_id, player_id, opponent_id,
			rating_before, rating_after, delta, outcome, recorded_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		tournamentID, change.MatchID, change.PlayerID, change.OpponentID,
		change.RatingBefore, change.RatingAfter, change.Delta, string(change.Outcome), formatTime(change.RecordedAt),
	)
	if err != nil {
		return mapSQLiteErr(err)
	}
	return nil
}

func (r *repo) ListRatingHistoryByPlayer(ctx context.Context, playerID string) ([]app.RatingHistoryEntry, error) {
	return r.listRatingHistory(
		ctx,
		`SELECT rh.id, rh.tournament_id, t.sport, rh.match_id, rh.player_id, rh.opponent_id,
		        rh.rating_before, rh.rating_after, rh.delta, rh.outcome, rh.recorded_at
		 FROM rating_history rh
		 JOIN tournaments t ON t.id = rh.tournament_id
		 WHERE rh.player_id = ?
		 ORDER BY rh.id DESC`,
		playerID,
	)
}

func (r *repo) ListAllRatingHistory(ctx context.Context) ([]app.RatingHistoryEntry, error) {
	return r.listRatingHistory(
		ctx,
		`SELECT rh.id, rh.tournament_id, t.sport, rh.match_id, rh.player_id, rh.opponent_id,
		        rh.rating_before, rh.rating_after, rh.delta, rh.outcome, rh.recorded_at
		 FROM rating_history rh
		 JOIN tournaments t ON t.id = rh.tournament_id
		 ORDER BY rh.id ASC`,
	)
}

func (r *repo) listRatingHistory(ctx context.Context, query string, args ...any) ([]app.RatingHistoryEntry, error) {
	rows, err := r.q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	entries := []app.RatingHistoryEntry{}
	for rows.Next() {
		var (
			e        app.RatingHistoryEntry
			outcome  string
			recorded string
		)
		if err := rows.Scan(
			&e.ID, &e.TournamentID, &e.Sport, &e.MatchID, &e.PlayerID, &e.OpponentID,
			&e.RatingBefore, &e.RatingAfter, &e.Delta, &outcome, &recorded,
		); err != nil {
			return nil, err
		}
		ts, err := parseTime(recorded)
		if err != nil {
			return nil, err
		}
		e.Outcome = domain.Outcome(outcome)
		e.RecordedAt = ts
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanPlayer(row rowScanner) (app.Player, error) {
	var (
		p       app.Player
		created string
	)
	if err := row.Scan(&p.ID, &p.Handle, &p.Name, &p.Elo, &created); err != nil {
		return app.Player{}, mapSQLiteErr(err)
	}
	ts, err := parseTime(created)
	if err != nil {
		return app.Player{}, err
	}
	p.CreatedAt = ts
	return p, nil
}

func scanTournament(row rowScanner) (app.Tournament, error) {
	var (
		t               app.Tournament
		format          string
		participantType string
		updateMemberInt int
		created         string
	)
	if err := row.Scan(
		&t.ID, &t.Name, &t.Sport, &format, &participantType, &updateMemberInt,
		&t.NumGroups, &t.KFactor, &t.Status, &t.WinnerID, &created,
	); err != nil {
		return app.Tournament{}, mapSQLiteErr(err)
	}
	ts, err := parseTime(created)
	if err != nil {
		return app.Tournament{}, err
	}
	t.Format = domain.Format(format)
	if participantType == "" {
		participantType = app.ParticipantTypeIndividual
	}
	t.ParticipantType = participantType
	t.UpdateMemberElo = updateMemberInt != 0
	t.CreatedAt = ts
	return t, nil
}

func scanMatch(row rowScanner) (domain.Match, error) {
	var (
		m          domain.Match
		allowDraws int
		isBye      int
		status     string
		nextSlot   string
	)
	if err := row.Scan(
		&m.ID, &m.TournamentID, &m.Group, &m.Round, &m.Position,
		&m.PlayerA, &m.PlayerB, &allowDraws, &isBye, &status,
		&m.ScoreA, &m.ScoreB, &m.WinnerID,
		&m.ReportedBy, &m.ReportedScoreA, &m.ReportedScoreB,
		&m.DisputedBy, &m.DisputedScoreA, &m.DisputedScoreB,
		&m.NextMatchID, &nextSlot,
	); err != nil {
		return domain.Match{}, mapSQLiteErr(err)
	}
	m.AllowDraws = allowDraws != 0
	m.IsBye = isBye != 0
	m.Status = domain.MatchStatus(status)
	m.NextMatchSlot = domain.Slot(nextSlot)
	return m, nil
}

func requireUpdatedRow(res sql.Result) error {
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return app.ErrNotFound
	}
	return nil
}

func mapSQLiteErr(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return app.ErrNotFound
	}
	msg := err.Error()
	if strings.Contains(msg, "UNIQUE constraint failed") || strings.Contains(msg, "PRIMARY KEY constraint failed") {
		return app.ErrConflict
	}
	return err
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

func parseTime(raw string) (time.Time, error) {
	return time.Parse(time.RFC3339Nano, raw)
}
