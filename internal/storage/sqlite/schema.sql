CREATE TABLE IF NOT EXISTS players (
    id         TEXT PRIMARY KEY,
    handle     TEXT NOT NULL UNIQUE,
    name       TEXT NOT NULL,
    elo        INTEGER NOT NULL,
    created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS tournaments (
    id                TEXT PRIMARY KEY,
    name              TEXT NOT NULL,
    sport             TEXT NOT NULL,
    format            TEXT NOT NULL,
    participant_type  TEXT NOT NULL DEFAULT 'individual',
    update_member_elo INTEGER NOT NULL DEFAULT 0,
    num_groups        INTEGER NOT NULL DEFAULT 0,
    k_factor          REAL NOT NULL,
    status            TEXT NOT NULL,
    winner_id         TEXT NOT NULL DEFAULT '',
    created_at        TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS teams (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS team_members (
    team_id   TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    player_id TEXT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    position  INTEGER NOT NULL,
    PRIMARY KEY (team_id, player_id)
);

CREATE TABLE IF NOT EXISTS team_sport_ratings (
    team_id    TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    sport      TEXT NOT NULL,
    elo        INTEGER NOT NULL,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (team_id, sport)
);

CREATE TABLE IF NOT EXISTS tournament_players (
    tournament_id TEXT NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    player_id     TEXT NOT NULL REFERENCES players(id),
    seed          INTEGER NOT NULL,
    PRIMARY KEY (tournament_id, player_id)
);

CREATE TABLE IF NOT EXISTS tournament_teams (
    tournament_id TEXT NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    team_id       TEXT NOT NULL REFERENCES teams(id),
    seed          INTEGER NOT NULL,
    PRIMARY KEY (tournament_id, team_id)
);

CREATE TABLE IF NOT EXISTS matches (
    id               TEXT PRIMARY KEY,
    tournament_id    TEXT NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    group_name       TEXT NOT NULL DEFAULT '',
    round            INTEGER NOT NULL,
    position         INTEGER NOT NULL,
    player_a         TEXT NOT NULL DEFAULT '',
    player_b         TEXT NOT NULL DEFAULT '',
    allow_draws      INTEGER NOT NULL,
    is_bye           INTEGER NOT NULL,
    status           TEXT NOT NULL,
    score_a          INTEGER NOT NULL DEFAULT 0,
    score_b          INTEGER NOT NULL DEFAULT 0,
    winner_id        TEXT NOT NULL DEFAULT '',
    reported_by      TEXT NOT NULL DEFAULT '',
    reported_score_a INTEGER NOT NULL DEFAULT 0,
    reported_score_b INTEGER NOT NULL DEFAULT 0,
    disputed_by      TEXT NOT NULL DEFAULT '',
    disputed_score_a INTEGER NOT NULL DEFAULT 0,
    disputed_score_b INTEGER NOT NULL DEFAULT 0,
    next_match_id    TEXT NOT NULL DEFAULT '',
    next_match_slot  TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS rating_history (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    tournament_id TEXT NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    match_id      TEXT NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
    player_id     TEXT NOT NULL REFERENCES players(id),
    opponent_id   TEXT NOT NULL REFERENCES players(id),
    rating_before INTEGER NOT NULL,
    rating_after  INTEGER NOT NULL,
    delta         INTEGER NOT NULL,
    outcome       TEXT NOT NULL,
    recorded_at   TEXT NOT NULL,
    UNIQUE(match_id, player_id)
);

CREATE TABLE IF NOT EXISTS player_sport_ratings (
    player_id  TEXT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    sport      TEXT NOT NULL,
    elo        INTEGER NOT NULL,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (player_id, sport)
);

CREATE INDEX IF NOT EXISTS idx_tournament_players_seed
    ON tournament_players(tournament_id, seed);

CREATE INDEX IF NOT EXISTS idx_matches_tournament_order
    ON matches(tournament_id, group_name, round, position);

CREATE INDEX IF NOT EXISTS idx_rating_history_player
    ON rating_history(player_id, id DESC);

CREATE INDEX IF NOT EXISTS idx_player_sport_ratings_sport_elo
    ON player_sport_ratings(sport, elo DESC);

CREATE INDEX IF NOT EXISTS idx_tournament_teams_seed
    ON tournament_teams(tournament_id, seed);
