import { useEffect, useMemo, useState } from 'react';
import { ApiClientError, apiClient } from '../api/client';
import { MatchCard } from '../components/MatchCard';
import { StandingsTable } from '../components/StandingsTable';
import { formatDelta, groupMatchesByGroup, groupMatchesByRound } from '../lib/bracketView';
import { routeToHash } from '../router';
import type {
  MatchUpdateOutput,
  Player,
  ReportMatchRequest,
  ResolveDisputeRequest,
  Team,
  TournamentDetail,
} from '../types/api';

interface TournamentDetailPageProps {
  tournamentId: string;
}

export function TournamentDetailPage({ tournamentId }: TournamentDetailPageProps) {
  const [detail, setDetail] = useState<TournamentDetail | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [lastUpdate, setLastUpdate] = useState<MatchUpdateOutput | null>(null);

  const loadDetail = async (showSpinner: boolean) => {
    if (showSpinner) {
      setLoading(true);
    }
    setError(null);
    try {
      const next = await apiClient.getTournamentDetail(tournamentId);
      setDetail(next);
    } catch (err) {
      setError(err instanceof ApiClientError ? err.message : 'Unable to load tournament details.');
    } finally {
      if (showSpinner) {
        setLoading(false);
      }
    }
  };

  useEffect(() => {
    setLastUpdate(null);
    void loadDetail(true);
  }, [tournamentId]);

  const playersById = useMemo(
    () => new Map<string, Player>((detail?.players ?? []).map((p) => [p.id, p])),
    [detail?.players],
  );
  const teamsById = useMemo(
    () => new Map<string, Team>((detail?.teams ?? []).map((tm) => [tm.id, tm])),
    [detail?.teams],
  );

  const handleReport = async (
    matchId: string,
    input: ReportMatchRequest,
  ): Promise<MatchUpdateOutput> => {
    const out = await apiClient.reportMatchResult(tournamentId, matchId, input);
    setLastUpdate(out);
    await loadDetail(false);
    return out;
  };

  const handleResolve = async (
    matchId: string,
    input: ResolveDisputeRequest,
  ): Promise<MatchUpdateOutput> => {
    const out = await apiClient.resolveMatchDispute(tournamentId, matchId, input);
    setLastUpdate(out);
    await loadDetail(false);
    return out;
  };

  if (loading) {
    return <p className="muted">Loading tournament...</p>;
  }

  if (error || !detail) {
    return (
      <div className="stack">
        <div className="banner banner-error">{error ?? 'Tournament not found.'}</div>
        <a href={routeToHash({ page: 'tournaments' })} className="btn">
          Back to Tournaments
        </a>
      </div>
    );
  }

  const { tournament, matches, standings, group_standings: groupStandings } = detail;
  const championPlayer = tournament.winner_id ? playersById.get(tournament.winner_id) : undefined;
  const championTeam = tournament.winner_id ? teamsById.get(tournament.winner_id) : undefined;
  const rounds = groupMatchesByRound(matches, tournament.format);
  const groupBuckets = groupMatchesByGroup(matches);

  return (
    <section>
      <div className="page-header">
        <div>
          <div className="row-wrap" style={{ marginBottom: '0.45rem' }}>
            <a href={routeToHash({ page: 'tournaments' })} className="muted">
              ← Tournaments
            </a>
          </div>
          <h1 className="page-title">{tournament.name}</h1>
          <div className="row-wrap" style={{ marginTop: '0.5rem' }}>
            <span className="badge badge-info">{tournament.sport}</span>
            <span className="badge">{tournament.format.replace('_', ' ')}</span>
            {tournament.participant_type === 'team' ? (
              <>
                <span className="badge">Teams</span>
                <span className="badge">
                  {tournament.update_member_elo
                    ? 'Updates Rated Members Elo'
                    : 'Team Elo Only'}
                </span>
              </>
            ) : null}
            <span className="badge">K = {tournament.k_factor}</span>
            <span className={`badge badge-${tournament.status}`}>{tournament.status}</span>
          </div>
        </div>
      </div>

      {tournament.status === 'completed' && tournament.winner_id ? (
        <div className="banner banner-champion">
          <strong>Champion:</strong>{' '}
          {championTeam ? (
            <>
              {championTeam.name} ({championTeam.members.map((m) => `@${m.handle}`).join(', ')})
            </>
          ) : championPlayer ? (
            <>
              {championPlayer.name} (
              <a href={routeToHash({ page: 'profile', handle: championPlayer.handle })}>
                @{championPlayer.handle}
              </a>
              )
            </>
          ) : (
            tournament.winner_id
          )}
        </div>
      ) : null}

      {lastUpdate ? (
        <div className="banner banner-success">
          <div className="row-wrap">
            <strong>Match updated:</strong>
            <span className={`badge badge-${lastUpdate.match.status}`}>{lastUpdate.match.status}</span>
            {lastUpdate.advanced_match ? (
              <span>
                Winner promoted to Round {lastUpdate.advanced_match.round} Match #
                {lastUpdate.advanced_match.position}.
              </span>
            ) : null}
            {lastUpdate.tournament_status === 'completed' ? (
              <span>Tournament completed!</span>
            ) : null}
          </div>
          {lastUpdate.rating_changes.length > 0 ? (
            <div className="row-wrap" style={{ marginTop: '0.45rem' }}>
              <span className="muted">Elo changes:</span>
              {lastUpdate.rating_changes.map((rc) => {
                const team = teamsById.get(rc.player_id);
                const player = playersById.get(rc.player_id);
                const label = team ? team.name : player ? `@${player.handle}` : rc.player_id;
                return (
                  <span key={rc.player_id} className="code-inline">
                    {label}: {rc.rating_before} → {rc.rating_after} ({formatDelta(rc.delta)})
                  </span>
                );
              })}
            </div>
          ) : null}
        </div>
      ) : null}

      {tournament.format === 'single_elimination' ? (
        <div className="bracket-scroll">
          <div className="bracket-grid">
            {rounds.map((col) => (
              <div key={col.round} className="round-column">
                <div className="round-header">{col.label}</div>
                {col.matches.map((match) => (
                  <MatchCard
                    key={match.id}
                    match={match}
                    playersById={playersById}
                    teamsById={teamsById}
                    onReport={handleReport}
                    onResolve={handleResolve}
                  />
                ))}
              </div>
            ))}
          </div>
        </div>
      ) : null}

      {tournament.format === 'league' ? (
        <div className="stack" style={{ gap: '1.5rem' }}>
          <StandingsTable
            standings={standings}
            playersById={playersById}
            teamsById={teamsById}
            title="League Standings"
          />
          {rounds.map((col) => (
            <div key={col.round} className="stack">
              <div className="round-header">{col.label}</div>
              <div className="match-grid">
                {col.matches.map((match) => (
                  <MatchCard
                    key={match.id}
                    match={match}
                    playersById={playersById}
                    teamsById={teamsById}
                    onReport={handleReport}
                    onResolve={handleResolve}
                  />
                ))}
              </div>
            </div>
          ))}
        </div>
      ) : null}

      {tournament.format === 'groups' ? (
        <div className="stack" style={{ gap: '2rem' }}>
          {groupBuckets.map((bucket) => {
            const tableRows = groupStandings[bucket.group] ?? [];
            return (
              <div key={bucket.group} className="stack" style={{ gap: '1rem' }}>
                <StandingsTable
                  standings={tableRows}
                  playersById={playersById}
                  teamsById={teamsById}
                  title={`Group ${bucket.group} Standings`}
                />
                <div className="match-grid">
                  {bucket.matches.map((match) => (
                    <MatchCard
                      key={match.id}
                      match={match}
                      playersById={playersById}
                      teamsById={teamsById}
                      onReport={handleReport}
                      onResolve={handleResolve}
                    />
                  ))}
                </div>
              </div>
            );
          })}
        </div>
      ) : null}
    </section>
  );
}
