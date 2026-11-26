import { useEffect, useMemo, useState, type FormEvent } from 'react';
import { ApiClientError, apiClient } from '../api/client';
import { routeToHash } from '../router';
import type { ParticipantType, Player, Team, Tournament, TournamentFormat } from '../types/api';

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
  const [teams, setTeams] = useState<Team[]>([]);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);

  const [name, setName] = useState('');
  const [sport, setSport] = useState('Football 5');
  const [format, setFormat] = useState<TournamentFormat>('single_elimination');
  const [participantType, setParticipantType] = useState<ParticipantType>('individual');
  const [numGroups, setNumGroups] = useState('2');
  const [kFactor, setKFactor] = useState('32');
  const [seedByElo, setSeedByElo] = useState(true);
  const [updateMemberElo, setUpdateMemberElo] = useState(true);
  const [selectedPlayerIds, setSelectedPlayerIds] = useState<string[]>([]);
  const [selectedTeamIds, setSelectedTeamIds] = useState<string[]>([]);
  const [creating, setCreating] = useState(false);
  const [createError, setCreateError] = useState<string | null>(null);

  const [teamName, setTeamName] = useState('');
  const [teamMemberIds, setTeamMemberIds] = useState<string[]>([]);
  const [creatingTeam, setCreatingTeam] = useState(false);
  const [teamError, setTeamError] = useState<string | null>(null);

  const playersById = useMemo(
    () => new Map(players.map((p) => [p.id, p])),
    [players],
  );
  const teamsById = useMemo(
    () => new Map(teams.map((tm) => [tm.id, tm])),
    [teams],
  );

  const loadData = async (sportHint: string) => {
    setLoading(true);
    setLoadError(null);
    try {
      const [tournamentList, playerList, teamList] = await Promise.all([
        apiClient.listTournaments(),
        apiClient.listPlayers(),
        apiClient.listTeams(sportHint || undefined),
      ]);
      setTournaments(tournamentList);
      setPlayers(playerList);
      setTeams(teamList);
    } catch (err) {
      setLoadError(err instanceof ApiClientError ? err.message : 'Unable to load tournaments.');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    void loadData(sport);
  }, []);

  useEffect(() => {
    let active = true;
    const refreshTeamElos = async () => {
      try {
        const list = await apiClient.listTeams(sport.trim() || undefined);
        if (active) {
          setTeams(list);
        }
      } catch {
        // Keep previously loaded teams if sport refresh fails silently.
      }
    };
    void refreshTeamElos();
    return () => {
      active = false;
    };
  }, [sport]);

  const toggleItem = (id: string, setter: (updater: (prev: string[]) => string[]) => void) => {
    setter((prev) => (prev.includes(id) ? prev.filter((item) => item !== id) : [...prev, id]));
  };

  const handleCreateTeam = async (event: FormEvent) => {
    event.preventDefault();
    setTeamError(null);
    if (!teamName.trim()) {
      setTeamError('Team name is required.');
      return;
    }
    if (teamMemberIds.length === 0) {
      setTeamError('Select at least 1 player for the team.');
      return;
    }
    setCreatingTeam(true);
    try {
      const created = await apiClient.createTeam({
        name: teamName.trim(),
        member_ids: teamMemberIds,
      });
      setTeamName('');
      setTeamMemberIds([]);
      const updated = await apiClient.listTeams(sport.trim() || undefined);
      setTeams(updated);
      setSelectedTeamIds((prev) => (prev.includes(created.id) ? prev : [...prev, created.id]));
    } catch (err) {
      setTeamError(err instanceof ApiClientError ? err.message : 'Failed to create team.');
    } finally {
      setCreatingTeam(false);
    }
  };

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault();
    setCreateError(null);

    if (!name.trim() || !sport.trim()) {
      setCreateError('Tournament name and sport are required.');
      return;
    }
    if (participantType === 'individual' && selectedPlayerIds.length < 2) {
      setCreateError('Select at least 2 players to generate a schedule.');
      return;
    }
    if (participantType === 'team' && selectedTeamIds.length < 2) {
      setCreateError('Select at least 2 teams to generate a schedule.');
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
        player_ids: participantType === 'individual' ? selectedPlayerIds : undefined,
        team_ids: participantType === 'team' ? selectedTeamIds : undefined,
        update_member_elo: participantType === 'team' ? updateMemberElo : undefined,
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
            Create individual or team brackets, leagues, or groups with automatic promotion and per-sport Elo updates.
          </p>
        </div>
      </div>

      {loadError ? <div className="banner banner-error">{loadError}</div> : null}

      <div className="two-col">
        <div className="stack">
          <div className="card">
            <h2 className="card-title">All Tournaments ({tournaments.length})</h2>
            {loading ? (
              <p className="muted">Loading tournaments...</p>
            ) : tournaments.length === 0 ? (
              <p className="muted">
                No tournaments created yet. Register at least 2 players or teams and launch your first bracket.
              </p>
            ) : (
              <div className="stack">
                {tournaments.map((tournament) => {
                  const winnerName = tournament.winner_id
                    ? tournament.participant_type === 'team'
                      ? teamsById.get(tournament.winner_id)?.name
                      : playersById.get(tournament.winner_id)?.name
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
                          {tournament.participant_type === 'team' ? (
                            <span className="badge">Teams</span>
                          ) : null}
                          <span className="muted" style={{ fontSize: '0.8rem' }}>
                            {new Date(tournament.created_at).toLocaleDateString()}
                          </span>
                        </div>
                      </div>
                      <div className="row-wrap">
                        {winnerName ? (
                          <span className="badge badge-confirmed">Winner: {winnerName}</span>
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
            <h2 className="card-title">Create Team ({teams.length})</h2>
            <form onSubmit={handleCreateTeam} className="form-grid">
              <div className="field">
                <label className="field-label" htmlFor="team-name">
                  Team Name
                </label>
                <input
                  id="team-name"
                  type="text"
                  className="input"
                  placeholder="Dream Duo"
                  value={teamName}
                  onChange={(e) => setTeamName(e.target.value)}
                />
              </div>

              <div className="field">
                <span className="field-label">Members ({teamMemberIds.length} selected)</span>
                {players.length === 0 ? (
                  <div className="match-note">
                    <a href={routeToHash({ page: 'leaderboard' })}>Register players first</a> to build teams.
                  </div>
                ) : (
                  <div className="player-checklist">
                    {players.map((player) => (
                      <label key={player.id} className="player-check-item">
                        <span className="row-wrap">
                          <input
                            type="checkbox"
                            checked={teamMemberIds.includes(player.id)}
                            onChange={() => toggleItem(player.id, setTeamMemberIds)}
                          />
                          <span>{player.name}</span>
                          <span className="muted">@{player.handle}</span>
                        </span>
                        <span className="code-inline">{player.elo}</span>
                      </label>
                    ))}
                  </div>
                )}
              </div>

              {teamError ? <p className="error-inline">{teamError}</p> : null}

              <button type="submit" className="btn" disabled={creatingTeam || players.length === 0}>
                {creatingTeam ? 'Creating Team...' : 'Create Team'}
              </button>
            </form>
          </div>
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
              <div className="field">
                <label className="field-label" htmlFor="tournament-participant-type">
                  Participant Type
                </label>
                <select
                  id="tournament-participant-type"
                  className="select"
                  value={participantType}
                  onChange={(e) => setParticipantType(e.target.value as ParticipantType)}
                >
                  <option value="individual">Individual Players</option>
                  <option value="team">Teams</option>
                </select>
              </div>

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

            <label className="checkbox-row">
              <input
                type="checkbox"
                checked={seedByElo}
                onChange={(e) => setSeedByElo(e.target.checked)}
              />
              <span>
                {participantType === 'team'
                  ? 'Seed teams by effective Elo (uses members’ sport Elo)'
                  : 'Seed participants by current sport Elo'}
              </span>
            </label>

            {participantType === 'team' ? (
              <label className="checkbox-row">
                <input
                  type="checkbox"
                  checked={updateMemberElo}
                  onChange={(e) => setUpdateMemberElo(e.target.checked)}
                />
                <span>
                  Update members&apos; individual Elo (only if already rated in this sport)
                </span>
              </label>
            ) : null}

            {participantType === 'individual' ? (
              <div className="field">
                <div className="row-wrap" style={{ justifyContent: 'space-between' }}>
                  <span className="field-label">
                    Players ({selectedPlayerIds.length} selected)
                  </span>
                  {players.length > 0 ? (
                    <div className="row-wrap">
                      <button
                        type="button"
                        className="btn btn-sm"
                        onClick={() => setSelectedPlayerIds(players.map((p) => p.id))}
                      >
                        Select All
                      </button>
                      <button
                        type="button"
                        className="btn btn-sm"
                        onClick={() => setSelectedPlayerIds([])}
                      >
                        Clear
                      </button>
                    </div>
                  ) : null}
                </div>

                {players.length < 2 ? (
                  <div className="match-note">
                    At least 2 registered players are required.{' '}
                    <a href={routeToHash({ page: 'leaderboard' })}>
                      Register players on the Leaderboard
                    </a>
                    .
                  </div>
                ) : (
                  <div className="player-checklist">
                    {players.map((player) => (
                      <label key={player.id} className="player-check-item">
                        <span className="row-wrap">
                          <input
                            type="checkbox"
                            checked={selectedPlayerIds.includes(player.id)}
                            onChange={() => toggleItem(player.id, setSelectedPlayerIds)}
                          />
                          <span>{player.name}</span>
                          <span className="muted">@{player.handle}</span>
                        </span>
                        <span className="code-inline">{player.elo}</span>
                      </label>
                    ))}
                  </div>
                )}
              </div>
            ) : (
              <div className="field">
                <div className="row-wrap" style={{ justifyContent: 'space-between' }}>
                  <span className="field-label">
                    Teams ({selectedTeamIds.length} selected)
                  </span>
                  {teams.length > 0 ? (
                    <div className="row-wrap">
                      <button
                        type="button"
                        className="btn btn-sm"
                        onClick={() => setSelectedTeamIds(teams.map((tm) => tm.id))}
                      >
                        Select All
                      </button>
                      <button
                        type="button"
                        className="btn btn-sm"
                        onClick={() => setSelectedTeamIds([])}
                      >
                        Clear
                      </button>
                    </div>
                  ) : null}
                </div>

                {teams.length < 2 ? (
                  <div className="match-note">
                    Create at least 2 teams using the form on the left to start a team tournament.
                  </div>
                ) : (
                  <div className="player-checklist">
                    {teams.map((team) => (
                      <label key={team.id} className="player-check-item">
                        <span className="stack" style={{ gap: '0.1rem' }}>
                          <span className="row-wrap">
                            <input
                              type="checkbox"
                              checked={selectedTeamIds.includes(team.id)}
                              onChange={() => toggleItem(team.id, setSelectedTeamIds)}
                            />
                            <span>{team.name}</span>
                          </span>
                          <span className="muted" style={{ fontSize: '0.76rem', paddingLeft: '1.35rem' }}>
                            {team.members.map((m) => `@${m.handle}`).join(', ')}
                          </span>
                        </span>
                        <span className="code-inline">{team.elo}</span>
                      </label>
                    ))}
                  </div>
                )}
              </div>
            )}

            {createError ? <p className="error-inline">{createError}</p> : null}

            <button
              type="submit"
              className="btn btn-primary"
              disabled={
                creating ||
                (participantType === 'individual' ? players.length < 2 : teams.length < 2)
              }
            >
              {creating ? 'Generating Schedule...' : 'Create Tournament'}
            </button>
          </form>
        </div>
      </div>
    </section>
  );
}
