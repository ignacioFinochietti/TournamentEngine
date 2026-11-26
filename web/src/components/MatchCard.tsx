import { useEffect, useState, type FormEvent } from 'react';
import { ApiClientError } from '../api/client';
import { getMatchActions } from '../lib/bracketView';
import { routeToHash } from '../router';
import type {
  Match,
  MatchUpdateOutput,
  Player,
  ReportMatchRequest,
  ResolveDisputeRequest,
  Team,
} from '../types/api';

interface MatchCardProps {
  match: Match;
  playersById: Map<string, Player>;
  teamsById?: Map<string, Team>;
  onReport: (matchId: string, input: ReportMatchRequest) => Promise<MatchUpdateOutput>;
  onResolve: (matchId: string, input: ResolveDisputeRequest) => Promise<MatchUpdateOutput>;
}

function renderParticipantSlot(
  participantId: string,
  playersById: Map<string, Player>,
  teamsById: Map<string, Team> | undefined,
  isByeSlot: boolean,
) {
  if (!participantId) {
    return <span className="muted">{isByeSlot ? 'BYE' : 'TBD'}</span>;
  }
  const team = teamsById?.get(participantId);
  if (team) {
    return (
      <span className="row-wrap">
        <span>{team.name}</span>
        <span className="muted" style={{ fontSize: '0.78rem' }}>
          ({team.members.map((m) => `@${m.handle}`).join(', ')})
        </span>
      </span>
    );
  }
  const player = playersById.get(participantId);
  if (!player) {
    return <span className="code-inline">{participantId}</span>;
  }
  return (
    <span className="row-wrap">
      <span>{player.name}</span>
      <a href={routeToHash({ page: 'profile', handle: player.handle })} className="muted">
        @{player.handle}
      </a>
    </span>
  );
}

function participantShortLabel(
  participantId: string,
  playersById: Map<string, Player>,
  teamsById?: Map<string, Team>,
): string {
  if (!participantId) {
    return 'TBD';
  }
  const team = teamsById?.get(participantId);
  if (team) {
    return team.name;
  }
  const player = playersById.get(participantId);
  return player ? `${player.name} (@${player.handle})` : participantId;
}

export function MatchCard({ match, playersById, teamsById, onReport, onResolve }: MatchCardProps) {
  const actions = getMatchActions(match);
  const [expanded, setExpanded] = useState(false);
  const [reporterId, setReporterId] = useState(actions.availableReporters[0] ?? '');
  const [scoreA, setScoreA] = useState(
    match.status === 'reported' ? String(match.reported_score_a) : '0',
  );
  const [scoreB, setScoreB] = useState(
    match.status === 'reported' ? String(match.reported_score_b) : '0',
  );
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const nextActions = getMatchActions(match);
    setReporterId(nextActions.availableReporters[0] ?? '');
    if (match.status === 'reported') {
      setScoreA(String(match.reported_score_a));
      setScoreB(String(match.reported_score_b));
    } else if (match.status === 'disputed') {
      setScoreA(String(match.reported_score_a));
      setScoreB(String(match.reported_score_b));
    } else {
      setScoreA('0');
      setScoreB('0');
    }
    setError(null);
    setExpanded(false);
  }, [match.id, match.status, match.reported_by, match.reported_score_a, match.reported_score_b]);

  const badgeLabel = match.is_bye ? 'bye' : match.status;
  const badgeClass = match.is_bye ? 'badge' : `badge badge-${match.status}`;

  const parseScores = (): { a: number; b: number } | null => {
    const a = Number(scoreA);
    const b = Number(scoreB);
    if (!Number.isInteger(a) || !Number.isInteger(b) || a < 0 || b < 0) {
      setError('Scores must be whole numbers (0 or greater).');
      return null;
    }
    if (!match.allow_draws && a === b) {
      setError('Draws are not allowed in elimination matches.');
      return null;
    }
    return { a, b };
  };

  const handleSubmitReport = async (event: FormEvent) => {
    event.preventDefault();
    setError(null);
    const parsed = parseScores();
    if (!parsed) {
      return;
    }
    if (!reporterId) {
      setError('Please select a participant reporting this result.');
      return;
    }
    setSubmitting(true);
    try {
      await onReport(match.id, {
        reporter_id: reporterId,
        score_a: parsed.a,
        score_b: parsed.b,
      });
    } catch (err) {
      setError(err instanceof ApiClientError ? err.message : 'Failed to submit match result.');
    } finally {
      setSubmitting(false);
    }
  };

  const handleConfirmReported = async () => {
    setError(null);
    const responderId = actions.availableReporters[0];
    if (!responderId) {
      setError('No opposing participant is available to confirm this result.');
      return;
    }
    setSubmitting(true);
    try {
      await onReport(match.id, {
        reporter_id: responderId,
        score_a: match.reported_score_a,
        score_b: match.reported_score_b,
      });
    } catch (err) {
      setError(err instanceof ApiClientError ? err.message : 'Failed to confirm match result.');
    } finally {
      setSubmitting(false);
    }
  };

  const handleResolve = async (event: FormEvent) => {
    event.preventDefault();
    setError(null);
    const parsed = parseScores();
    if (!parsed) {
      return;
    }
    setSubmitting(true);
    try {
      await onResolve(match.id, { score_a: parsed.a, score_b: parsed.b });
    } catch (err) {
      setError(err instanceof ApiClientError ? err.message : 'Failed to resolve dispute.');
    } finally {
      setSubmitting(false);
    }
  };

  const displayScoreA =
    match.status === 'confirmed'
      ? match.score_a
      : match.status === 'reported'
        ? match.reported_score_a
        : '—';
  const displayScoreB =
    match.status === 'confirmed'
      ? match.score_b
      : match.status === 'reported'
        ? match.reported_score_b
        : '—';

  return (
    <article className="match-card">
      <div className="match-card-head">
        <span>
          Match #{match.position}
          {match.group ? ` • Group ${match.group}` : ''}
        </span>
        <span className={badgeClass}>{badgeLabel}</span>
      </div>

      <div className="match-players">
        <div
          className={`match-player-row${match.winner_id && match.winner_id === match.player_a ? ' is-winner' : ''}`}
        >
          {renderParticipantSlot(match.player_a, playersById, teamsById, match.is_bye && !match.player_a)}
          <span className="match-score-box">{displayScoreA}</span>
        </div>
        <div
          className={`match-player-row${match.winner_id && match.winner_id === match.player_b ? ' is-winner' : ''}`}
        >
          {renderParticipantSlot(match.player_b, playersById, teamsById, match.is_bye && !match.player_b)}
          <span className="match-score-box">{displayScoreB}</span>
        </div>
      </div>

      {match.status === 'scheduled' && actions.canReport ? (
        <div className="match-action-box">
          {!expanded ? (
            <button
              type="button"
              className="btn btn-sm"
              onClick={() => setExpanded(true)}
            >
              Report Score
            </button>
          ) : (
            <form onSubmit={handleSubmitReport} className="form-grid">
              <div className="field">
                <label className="field-label" htmlFor={`reporter-${match.id}`}>
                  Reporting as
                </label>
                <select
                  id={`reporter-${match.id}`}
                  className="select"
                  value={reporterId}
                  onChange={(e) => setReporterId(e.target.value)}
                >
                  {actions.availableReporters.map((id) => (
                    <option key={id} value={id}>
                      {participantShortLabel(id, playersById, teamsById)}
                    </option>
                  ))}
                </select>
              </div>
              <div className="score-inputs">
                <input
                  type="number"
                  min={0}
                  step={1}
                  className="input"
                  aria-label="Player A score"
                  value={scoreA}
                  onChange={(e) => setScoreA(e.target.value)}
                />
                <span className="muted">vs</span>
                <input
                  type="number"
                  min={0}
                  step={1}
                  className="input"
                  aria-label="Player B score"
                  value={scoreB}
                  onChange={(e) => setScoreB(e.target.value)}
                />
              </div>
              {error ? <p className="error-inline">{error}</p> : null}
              <div className="row-wrap">
                <button type="submit" className="btn btn-primary btn-sm" disabled={submitting}>
                  {submitting ? 'Submitting...' : 'Submit Result'}
                </button>
                <button
                  type="button"
                  className="btn btn-sm"
                  disabled={submitting}
                  onClick={() => {
                    setExpanded(false);
                    setError(null);
                  }}
                >
                  Cancel
                </button>
              </div>
            </form>
          )}
        </div>
      ) : null}

      {match.status === 'reported' && actions.canReport ? (
        <div className="match-action-box">
          <div className="match-note">
            Reported by <strong>{participantShortLabel(match.reported_by, playersById, teamsById)}</strong>:{' '}
            <strong>
              {match.reported_score_a} – {match.reported_score_b}
            </strong>
          </div>
          <div className="row-wrap">
            <button
              type="button"
              className="btn btn-primary btn-sm"
              disabled={submitting}
              onClick={handleConfirmReported}
            >
              {submitting ? 'Confirming...' : 'Confirm Score'}
            </button>
            <button
              type="button"
              className="btn btn-amber btn-sm"
              disabled={submitting}
              onClick={() => setExpanded((prev) => !prev)}
            >
              {expanded ? 'Hide Counter-Score' : 'Dispute Score'}
            </button>
          </div>
          {expanded ? (
            <form onSubmit={handleSubmitReport} className="form-grid">
              <div className="field-hint">
                Responder: {participantShortLabel(reporterId, playersById, teamsById)}
              </div>
              <div className="score-inputs">
                <input
                  type="number"
                  min={0}
                  step={1}
                  className="input"
                  aria-label="Counter score A"
                  value={scoreA}
                  onChange={(e) => setScoreA(e.target.value)}
                />
                <span className="muted">vs</span>
                <input
                  type="number"
                  min={0}
                  step={1}
                  className="input"
                  aria-label="Counter score B"
                  value={scoreB}
                  onChange={(e) => setScoreB(e.target.value)}
                />
              </div>
              <button type="submit" className="btn btn-danger btn-sm" disabled={submitting}>
                {submitting ? 'Submitting...' : 'Submit Different Score (Dispute)'}
              </button>
            </form>
          ) : null}
          {error ? <p className="error-inline">{error}</p> : null}
        </div>
      ) : null}

      {match.status === 'disputed' && actions.canResolveDispute ? (
        <div className="match-action-box">
          <div className="match-note">
            <div>
              Claim 1 ({participantShortLabel(match.reported_by, playersById, teamsById)}):{' '}
              <strong>
                {match.reported_score_a} – {match.reported_score_b}
              </strong>
            </div>
            <div>
              Claim 2 ({participantShortLabel(match.disputed_by, playersById, teamsById)}):{' '}
              <strong>
                {match.disputed_score_a} – {match.disputed_score_b}
              </strong>
            </div>
          </div>
          <form onSubmit={handleResolve} className="form-grid">
            <div className="field-label">Resolve Dispute (Organizer)</div>
            <div className="score-inputs">
              <input
                type="number"
                min={0}
                step={1}
                className="input"
                aria-label="Authoritative score A"
                value={scoreA}
                onChange={(e) => setScoreA(e.target.value)}
              />
              <span className="muted">vs</span>
              <input
                type="number"
                min={0}
                step={1}
                className="input"
                aria-label="Authoritative score B"
                value={scoreB}
                onChange={(e) => setScoreB(e.target.value)}
              />
            </div>
            {error ? <p className="error-inline">{error}</p> : null}
            <button type="submit" className="btn btn-primary btn-sm" disabled={submitting}>
              {submitting ? 'Resolving...' : 'Confirm Official Score'}
            </button>
          </form>
        </div>
      ) : null}
    </article>
  );
}
