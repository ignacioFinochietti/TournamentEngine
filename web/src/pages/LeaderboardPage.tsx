import { useEffect, useState, type FormEvent } from 'react';
import { ApiClientError, apiClient } from '../api/client';
import { formatWinRate } from '../lib/bracketView';
import { routeToHash } from '../router';
import type { LeaderboardEntry } from '../types/api';

export function LeaderboardPage() {
  const [entries, setEntries] = useState<LeaderboardEntry[]>([]);
  const [sports, setSports] = useState<string[]>([]);
  const [selectedSport, setSelectedSport] = useState('');
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);

  const [handle, setHandle] = useState('');
  const [name, setName] = useState('');
  const [initialElo, setInitialElo] = useState('1200');
  const [submitting, setSubmitting] = useState(false);
  const [formError, setFormError] = useState<string | null>(null);
  const [createdHandle, setCreatedHandle] = useState<string | null>(null);

  const loadLeaderboard = async (sportFilter: string) => {
    setLoading(true);
    setLoadError(null);
    try {
      const [list, sportList] = await Promise.all([
        apiClient.getLeaderboard(sportFilter || undefined),
        apiClient.listSports(),
      ]);
      setEntries(list);
      setSports(sportList);
    } catch (err) {
      setLoadError(err instanceof ApiClientError ? err.message : 'Unable to load leaderboard.');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    void loadLeaderboard(selectedSport);
  }, [selectedSport]);

  const handleRegister = async (event: FormEvent) => {
    event.preventDefault();
    setFormError(null);
    setCreatedHandle(null);

    const trimmedHandle = handle.trim();
    const trimmedName = name.trim();
    if (!trimmedHandle || !trimmedName) {
      setFormError('Handle and display name are required.');
      return;
    }

    const parsedElo = initialElo.trim() ? Number(initialElo) : undefined;
    if (parsedElo !== undefined && (!Number.isInteger(parsedElo) || parsedElo < 0)) {
      setFormError('Initial Elo must be a whole number (0 or greater).');
      return;
    }

    setSubmitting(true);
    try {
      const player = await apiClient.createPlayer({
        handle: trimmedHandle,
        name: trimmedName,
        initial_elo: parsedElo,
      });
      setHandle('');
      setName('');
      setInitialElo('1200');
      setCreatedHandle(player.handle);
      await loadLeaderboard(selectedSport);
    } catch (err) {
      setFormError(err instanceof ApiClientError ? err.message : 'Failed to register player.');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <section>
      <div className="page-header">
        <div>
          <h1 className="page-title">
            {selectedSport ? `Elo Leaderboard — ${selectedSport}` : 'Global Elo Leaderboard'}
          </h1>
          <p className="page-subtitle">
            Register players and inspect live global or per-sport ratings, match records, and profiles.
          </p>
        </div>

        <div className="field" style={{ minWidth: '210px' }}>
          <label className="field-label" htmlFor="leaderboard-sport-filter">
            Filter by Sport
          </label>
          <select
            id="leaderboard-sport-filter"
            className="select"
            value={selectedSport}
            onChange={(e) => setSelectedSport(e.target.value)}
          >
            <option value="">All Sports (Global)</option>
            {sports.map((sport) => (
              <option key={sport} value={sport}>
                {sport}
              </option>
            ))}
          </select>
        </div>
      </div>

      {loadError ? <div className="banner banner-error">{loadError}</div> : null}

      <div className="two-col">
        <div className="card">
          <h2 className="card-title">Live Rankings ({entries.length})</h2>
          {loading ? (
            <p className="muted">Loading rankings...</p>
          ) : entries.length === 0 ? (
            <p className="muted">
              {selectedSport
                ? `No confirmed matches recorded for ${selectedSport} yet.`
                : 'No players registered yet. Add the first competitor on the right.'}
            </p>
          ) : (
            <div className="table-wrap">
              <table className="data-table">
                <thead>
                  <tr>
                    <th>Rank</th>
                    <th>Player</th>
                    <th className="num-col">Elo</th>
                    <th className="num-col">Played</th>
                    <th className="num-col">W-D-L</th>
                    <th className="num-col">Win Rate</th>
                  </tr>
                </thead>
                <tbody>
                  {entries.map((entry) => (
                    <tr key={entry.player.id}>
                      <td>#{entry.rank}</td>
                      <td>
                        <div className="row-wrap">
                          <strong>{entry.player.name}</strong>
                          <a href={routeToHash({ page: 'profile', handle: entry.player.handle })}>
                            @{entry.player.handle}
                          </a>
                        </div>
                      </td>
                      <td className="num-col">
                        <strong>{entry.player.elo}</strong>
                      </td>
                      <td className="num-col">{entry.stats.played}</td>
                      <td className="num-col">
                        {entry.stats.wins}-{entry.stats.draws}-{entry.stats.losses}
                      </td>
                      <td className="num-col">{formatWinRate(entry.stats.win_rate)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>

        <div className="card">
          <h2 className="card-title">Register Player</h2>
          <form onSubmit={handleRegister} className="form-grid">
            <div className="field">
              <label className="field-label" htmlFor="player-handle">
                Handle
              </label>
              <input
                id="player-handle"
                type="text"
                className="input"
                placeholder="alice_1"
                value={handle}
                onChange={(e) => setHandle(e.target.value)}
              />
              <span className="field-hint">
                Lowercase letters, digits, underscores, or hyphens (2–32 chars).
              </span>
            </div>

            <div className="field">
              <label className="field-label" htmlFor="player-name">
                Display Name
              </label>
              <input
                id="player-name"
                type="text"
                className="input"
                placeholder="Alice"
                value={name}
                onChange={(e) => setName(e.target.value)}
              />
            </div>

            <div className="field">
              <label className="field-label" htmlFor="player-elo">
                Initial Elo
              </label>
              <input
                id="player-elo"
                type="number"
                min={0}
                step={1}
                className="input"
                value={initialElo}
                onChange={(e) => setInitialElo(e.target.value)}
              />
            </div>

            {formError ? <p className="error-inline">{formError}</p> : null}
            {createdHandle ? (
              <div className="banner banner-success" style={{ marginBottom: 0 }}>
                Player{' '}
                <a href={routeToHash({ page: 'profile', handle: createdHandle })}>
                  @{createdHandle}
                </a>{' '}
                registered!
              </div>
            ) : null}

            <button type="submit" className="btn btn-primary" disabled={submitting}>
              {submitting ? 'Registering...' : 'Register Player'}
            </button>
          </form>
        </div>
      </div>
    </section>
  );
}
