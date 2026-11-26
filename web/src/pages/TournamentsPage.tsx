import { useEffect, useMemo, useState, type FormEvent } from 'react';
import { ApiClientError, apiClient } from '../api/client';
import { routeToHash } from '../router';
import type { Player, Tournament, TournamentFormat } from '../types/api';

function formatLabel(format: TournamentFormat): string {
  switch (format) {
    case 'single_elimination':
      return 'Single Elimination';
    case 'league':
      return 'League';
    case 'groups':
      return 'Groups';
  }
}

export function TournamentsPage() {
  const [tournaments, setTournaments] = useState<Tournament[]>([]);
  const [players, setPlayers] = useState<Player[]>([]);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);

  const [name, setName] = useState('');
  const [sport, setSport] = useState('Football 5');
  const [format, setFormat] = useState<TournamentFormat>('single_elimination');
  const [numGroups, setNumGroups] = useState('2');
  const [kFactor, setKFactor] = useState('32');
  const [seedByElo, setSeedByElo] = useState(true);
  const [selectedIds, setSelectedIds] = useState<string[]>([]);
  const [creating, setCreating] = useState(false);
  const [createError, setCreateError] = useState<string | null>(null);

  const playersById = useMemo(
    () => new Map(players.map((p) => [p.id, p])),
    [players],
  );

  const loadData = async () => {
    setLoading(true);
    setLoadError(null);
    try {
      const [tournamentList, playerList] = await Promise.all([
        apiClient.listTournaments(),
        apiClient.listPlayers(),
      ]);
      setTournaments(tournamentList);
      setPlayers(playerList);
    } catch (err) {
      setLoadError(err instanceof ApiClientError ? err.message : 'Unable to load tournaments.');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    void loadData();
  }, []);

  const togglePlayer = (playerId: string) => {
    setSelectedIds((prev) =>
      prev.includes(playerId) ? prev.filter((id) => id !== playerId) : [...prev, playerId],
    );
  };

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault();
    setCreateError(null);

    if (!name.trim() || !sport.trim()) {
      setCreateError('Tournament name and sport are required.');
      return;
    }
    if (selectedIds.length < 2) {
      setCreateError('Select at least 2 players to generate a schedule.');
      return;
    }

    const parsedK = Number(kFactor);
    if (!Number.isFinite(parsedK) || parsedK <= 0) {
      setCreateError('K-factor must be a positive number.');
      return;
    }

    const parsedGroups = Number(numGroups);
    if (format === 'groups' && (!Number.isInteger(parsedGroups) || parsedGroups < 2)) {
      setCreateError('Groups format requires at least 2 groups.');
      return;
    }

    setCreating(true);
    try {
      const created = await apiClient.createTournament({
        name: name.trim(),
        sport: sport.trim(),
        format,
        player_ids: selectedIds,
        num_groups: format === 'groups' ? parsedGroups : undefined,
        k_factor: parsedK,
        seed_by_elo: seedByElo,
      });
      window.location.hash = routeToHash({ page: 'tournament', id: created.tournament.id });
    } catch (err) {
      setCreateError(err instanceof ApiClientError ? err.message : 'Failed to create tournament.');
    } finally {
      setCreating(false);
    }
  };

  return (
    <section>
      <div className="page-header">
        <div>
          <h1 className="page-title">Tournaments</h1>
          <p className="page-subtitle">
            Create brackets, leagues, or group stages with automatic winner promotion and live Elo updates.
          </p>
        </div>
      </div>

      {loadError ? <div className="banner banner-error">{loadError}</div> : null}

      <div className="two-col">
        <div className="card">
          <h2 className="card-title">All Tournaments ({tournaments.length})</h2>
          {loading ? (
            <p className="muted">Loading tournaments...</p>
          ) : tournaments.length === 0 ? (
            <p className="muted">
              No tournaments created yet. Register at least 2 players and launch your first bracket.
            </p>
          ) : (
            <div className="stack">
              {tournaments.map((tournament) => {
                const winner = tournament.winner_id
                  ? playersById.get(tournament.winner_id)
                  : undefined;
                return (
                  <a
                    key={tournament.id}
                    href={routeToHash({ page: 'tournament', id: tournament.id })}
                    className="tournament-list-item"
                  >
                    <div className="stack" style={{ gap: '0.35rem' }}>
                      <strong>{tournament.name}</strong>
                      <div className="row-wrap">
                        <span className="badge badge-info">{tournament.sport}</span>
                        <span className="badge">{formatLabel(tournament.format)}</span>
                        <span className="muted" style={{ fontSize: '0.8rem' }}>
                          {new Date(tournament.created_at).toLocaleDateString()}
                        </span>
                      </div>
                    </div>
                    <div className="row-wrap">
                      {winner ? (
                        <span className="badge badge-confirmed">Winner: {winner.name}</span>
                      ) : null}
                      <span className={`badge badge-${tournament.status}`}>{tournament.status}</span>
                    </div>
                  </a>
                );
              })}
            </div>
          )}
        </div>

        <div className="card">
          <h2 className="card-title">Create Tournament</h2>
          <form onSubmit={handleSubmit} className="form-grid">
            <div className="field">
              <label className="field-label" htmlFor="tournament-name">
                Tournament Name
              </label>
              <input
                id="tournament-name"
                type="text"
                className="input"
                placeholder="Summer Cup 2026"
                value={name}
                onChange={(e) => setName(e.target.value)}
              />
            </div>

            <div className="form-row-2">
              <div className="field">
                <label className="field-label" htmlFor="tournament-sport">
                  Sport / Game
                </label>
                <input
                  id="tournament-sport"
                  type="text"
                  className="input"
                  placeholder="Football 5, Padel, CS2"
                  value={sport}
                  onChange={(e) => setSport(e.target.value)}
                />
              </div>

              <div className="field">
                <label className="field-label" htmlFor="tournament-format">
                  Format
                </label>
                <select
                  id="tournament-format"
                  className="select"
                  value={format}
                  onChange={(e) => setFormat(e.target.value as TournamentFormat)}
                >
                  <option value="single_elimination">Single Elimination</option>
                  <option value="league">League (Round-Robin)</option>
                  <option value="groups">Groups</option>
                </select>
              </div>
            </div>

            <div className="form-row-2">
              {format === 'groups' ? (
                <div className="field">
                  <label className="field-label" htmlFor="tournament-groups">
                    Number of Groups
                  </label>
                  <input
                    id="tournament-groups"
                    type="number"
                    min={2}
                    step={1}
                    className="input"
                    value={numGroups}
                    onChange={(e) => setNumGroups(e.target.value)}
                  />
                </div>
              ) : null}

              <div className="field">
                <label className="field-label" htmlFor="tournament-kfactor">
                  Elo K-Factor
                </label>
                <input
                  id="tournament-kfactor"
                  type="number"
                  min={1}
                  step={1}
                  className="input"
                  value={kFactor}
                  onChange={(e) => setKFactor(e.target.value)}
                />
              </div>
            </div>

            <label className="checkbox-row">
              <input
                type="checkbox"
                checked={seedByElo}
                onChange={(e) => setSeedByElo(e.target.checked)}
              />
              <span>Seed participants by current Elo rating</span>
            </label>

            <div className="field">
              <div className="row-wrap" style={{ justifyContent: 'space-between' }}>
                <span className="field-label">
                  Players ({selectedIds.length} selected)
                </span>
                {players.length > 0 ? (
                  <div className="row-wrap">
                    <button
                      type="button"
                      className="btn btn-sm"
                      onClick={() => setSelectedIds(players.map((p) => p.id))}
                    >
                      Select All
                    </button>
                    <button
                      type="button"
                      className="btn btn-sm"
                      onClick={() => setSelectedIds([])}
                    >
                      Clear
                    </button>
                  </div>
                ) : null}
              </div>

              {players.length < 2 ? (
                <div className="match-note">
                  At least 2 registered players are required.{' '}
                  <a href={routeToHash({ page: 'leaderboard' })}>Register players on the Leaderboard</a>.
                </div>
              ) : (
                <div className="player-checklist">
                  {players.map((player) => {
                    const checked = selectedIds.includes(player.id);
                    return (
                      <label key={player.id} className="player-check-item">
                        <span className="row-wrap">
                          <input
                            type="checkbox"
                            checked={checked}
                            onChange={() => togglePlayer(player.id)}
                          />
                          <span>{player.name}</span>
                          <span className="muted">@{player.handle}</span>
                        </span>
                        <span className="code-inline">{player.elo}</span>
                      </label>
                    );
                  })}
                </div>
              )}
            </div>

            {createError ? <p className="error-inline">{createError}</p> : null}

            <button
              type="submit"
              className="btn btn-primary"
              disabled={creating || players.length < 2}
            >
              {creating ? 'Generating Schedule...' : 'Create Tournament'}
            </button>
          </form>
        </div>
      </div>
    </section>
  );
}
