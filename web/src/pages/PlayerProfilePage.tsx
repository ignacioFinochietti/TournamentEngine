import { useEffect, useMemo, useState } from 'react';
import { ApiClientError, apiClient } from '../api/client';
import { formatDelta, formatWinRate } from '../lib/bracketView';
import { routeToHash } from '../router';
import type { Player, PlayerProfile } from '../types/api';

interface PlayerProfilePageProps {
  handle: string;
}

export function PlayerProfilePage({ handle }: PlayerProfilePageProps) {
  const [profile, setProfile] = useState<PlayerProfile | null>(null);
  const [players, setPlayers] = useState<Player[]>([]);
  const [selectedSport, setSelectedSport] = useState('');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    setSelectedSport('');
  }, [handle]);

  useEffect(() => {
    let active = true;
    const loadProfile = async () => {
      setLoading(true);
      setError(null);
      setCopied(false);
      try {
        const [profileData, allPlayers] = await Promise.all([
          apiClient.getPublicProfile(handle, selectedSport || undefined),
          apiClient.listPlayers(),
        ]);
        if (!active) {
          return;
        }
        setProfile(profileData);
        setPlayers(allPlayers);
      } catch (err) {
        if (!active) {
          return;
        }
        setError(err instanceof ApiClientError ? err.message : 'Unable to load player profile.');
      } finally {
        if (active) {
          setLoading(false);
        }
      }
    };

    void loadProfile();
    return () => {
      active = false;
    };
  }, [handle, selectedSport]);

  const playersById = useMemo(
    () => new Map(players.map((p) => [p.id, p])),
    [players],
  );

  const handleCopyLink = async () => {
    try {
      await navigator.clipboard.writeText(window.location.href);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      setCopied(false);
    }
  };

  if (loading) {
    return <p className="muted">Loading player profile...</p>;
  }

  if (error || !profile) {
    return (
      <div className="stack">
        <div className="banner banner-error">{error ?? 'Player profile not found.'}</div>
        <a href={routeToHash({ page: 'leaderboard' })} className="btn">
          Back to Leaderboard
        </a>
      </div>
    );
  }

  const { player, stats, rank, sport_ratings: sportRatings, rating_history: history } = profile;

  return (
    <section>
      <div className="page-header">
        <div>
          <div className="row-wrap" style={{ marginBottom: '0.45rem' }}>
            <a href={routeToHash({ page: 'leaderboard' })} className="muted">
              ← Leaderboard
            </a>
          </div>
          <h1 className="page-title">{player.name}</h1>
          <div className="row-wrap" style={{ marginTop: '0.45rem' }}>
            <span className="code-inline">@{player.handle}</span>
            <span className="badge badge-info">
              {rank > 0 ? `Rank #${rank}` : 'Unranked'}
            </span>
            <span className="badge badge-confirmed">{player.elo} Elo</span>
            {selectedSport ? (
              <span className="badge">{selectedSport}</span>
            ) : null}
          </div>
        </div>

        <button type="button" className="btn" onClick={() => void handleCopyLink()}>
          {copied ? 'Copied!' : 'Copy Shareable Link'}
        </button>
      </div>

      {sportRatings.length > 0 ? (
        <div className="card" style={{ marginBottom: '1.25rem' }}>
          <div className="row-wrap" style={{ justifyContent: 'space-between', marginBottom: '0.75rem' }}>
            <h2 className="card-title" style={{ margin: 0 }}>
              Ratings by Sport
            </h2>
            <div className="row-wrap">
              <button
                type="button"
                className={`btn btn-sm${selectedSport === '' ? ' btn-primary' : ''}`}
                onClick={() => setSelectedSport('')}
              >
                All Sports (Global)
              </button>
              {sportRatings.map((sr) => (
                <button
                  key={sr.sport}
                  type="button"
                  className={`btn btn-sm${selectedSport === sr.sport ? ' btn-primary' : ''}`}
                  onClick={() => setSelectedSport(sr.sport)}
                >
                  {sr.sport}: {sr.elo}
                </button>
              ))}
            </div>
          </div>
          <div className="table-wrap">
            <table className="data-table">
              <thead>
                <tr>
                  <th>Sport</th>
                  <th className="num-col">Elo</th>
                  <th className="num-col">Played</th>
                  <th className="num-col">W-D-L</th>
                  <th className="num-col">Win Rate</th>
                </tr>
              </thead>
              <tbody>
                {sportRatings.map((sr) => (
                  <tr key={sr.sport}>
                    <td>
                      <span className="badge badge-info">{sr.sport}</span>
                    </td>
                    <td className="num-col">
                      <strong>{sr.elo}</strong>
                    </td>
                    <td className="num-col">{sr.stats.played}</td>
                    <td className="num-col">
                      {sr.stats.wins}-{sr.stats.draws}-{sr.stats.losses}
                    </td>
                    <td className="num-col">{formatWinRate(sr.stats.win_rate)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      ) : null}

      <div className="stats-grid">
        <div className="stat-card">
          <div className="stat-label">Played</div>
          <div className="stat-value">{stats.played}</div>
        </div>
        <div className="stat-card">
          <div className="stat-label">Wins</div>
          <div className="stat-value">{stats.wins}</div>
        </div>
        <div className="stat-card">
          <div className="stat-label">Draws</div>
          <div className="stat-value">{stats.draws}</div>
        </div>
        <div className="stat-card">
          <div className="stat-label">Losses</div>
          <div className="stat-value">{stats.losses}</div>
        </div>
        <div className="stat-card">
          <div className="stat-label">Win Rate</div>
          <div className="stat-value">{formatWinRate(stats.win_rate)}</div>
        </div>
      </div>

      <div className="card">
        <h2 className="card-title">
          {selectedSport ? `Elo Rating History — ${selectedSport}` : 'Elo Rating History'} ({history.length})
        </h2>
        {history.length === 0 ? (
          <p className="muted">No confirmed matches recorded yet for this player.</p>
        ) : (
          <div className="table-wrap">
            <table className="data-table">
              <thead>
                <tr>
                  <th>Outcome</th>
                  <th>Sport</th>
                  <th>Opponent</th>
                  <th className="num-col">Rating</th>
                  <th className="num-col">Delta</th>
                  <th>Tournament</th>
                  <th>Date</th>
                </tr>
              </thead>
              <tbody>
                {history.map((item) => {
                  const opponent = playersById.get(item.opponent_id);
                  const deltaClass =
                    item.delta > 0 ? 'delta-pos' : item.delta < 0 ? 'delta-neg' : 'delta-zero';
                  return (
                    <tr key={item.id}>
                      <td>
                        <span className={`badge badge-${item.outcome}`}>{item.outcome}</span>
                      </td>
                      <td>
                        <span className="badge">{item.sport || '—'}</span>
                      </td>
                      <td>
                        {opponent ? (
                          <div className="row-wrap">
                            <span>{opponent.name}</span>
                            <a href={routeToHash({ page: 'profile', handle: opponent.handle })}>
                              @{opponent.handle}
                            </a>
                          </div>
                        ) : (
                          <span className="code-inline">{item.opponent_id}</span>
                        )}
                      </td>
                      <td className="num-col">
                        {item.rating_before} → <strong>{item.rating_after}</strong>
                      </td>
                      <td className={`num-col ${deltaClass}`}>{formatDelta(item.delta)}</td>
                      <td>
                        <a href={routeToHash({ page: 'tournament', id: item.tournament_id })}>
                          View Tournament
                        </a>
                      </td>
                      <td className="muted">{new Date(item.recorded_at).toLocaleString()}</td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </section>
  );
}
