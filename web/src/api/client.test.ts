import { describe, expect, it, vi } from 'vitest';
import { ApiClientError, createApiClient, normalizeBaseUrl } from './client';

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

describe('normalizeBaseUrl', () => {
  it('defaults to localhost:8080 and strips trailing slashes', () => {
    expect(normalizeBaseUrl(undefined)).toBe('http://localhost:8080');
    expect(normalizeBaseUrl('')).toBe('http://localhost:8080');
    expect(normalizeBaseUrl('http://localhost:8080///')).toBe('http://localhost:8080');
  });
});

describe('API client', () => {
  it('calls player endpoints with exact paths and JSON payloads', async () => {
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(
        jsonResponse(
          {
            id: 'p-1',
            handle: 'alice_1',
            name: 'Alice',
            elo: 1200,
            created_at: '2026-11-26T00:00:00Z',
          },
          201,
        ),
      )
      .mockResolvedValueOnce(jsonResponse({ players: [] }))
      .mockResolvedValueOnce(jsonResponse({ entries: [] }))
      .mockResolvedValueOnce(
        jsonResponse({
          rank: 1,
          player: {
            id: 'p-1',
            handle: 'alice_1',
            name: 'Alice',
            elo: 1200,
            created_at: '2026-11-26T00:00:00Z',
          },
          stats: { played: 0, wins: 0, draws: 0, losses: 0, win_rate: 0 },
          rating_history: [],
        }),
      );

    const api = createApiClient('http://127.0.0.1:8080/', fetchMock);

    const created = await api.createPlayer({
      handle: 'alice_1',
      name: 'Alice',
      initial_elo: 1200,
    });
    expect(created.handle).toBe('alice_1');
    expect(fetchMock).toHaveBeenNthCalledWith(1, 'http://127.0.0.1:8080/api/v1/players', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ handle: 'alice_1', name: 'Alice', initial_elo: 1200 }),
    });

    expect(await api.listPlayers()).toEqual([]);
    expect(fetchMock).toHaveBeenNthCalledWith(2, 'http://127.0.0.1:8080/api/v1/players', {
      method: 'GET',
    });

    expect(await api.getLeaderboard()).toEqual([]);
    expect(fetchMock).toHaveBeenNthCalledWith(3, 'http://127.0.0.1:8080/api/v1/leaderboard', {
      method: 'GET',
    });

    const profile = await api.getPublicProfile('alice 1');
    expect(profile.rank).toBe(1);
    expect(fetchMock).toHaveBeenNthCalledWith(
      4,
      'http://127.0.0.1:8080/api/v1/profiles/alice%201',
      { method: 'GET' },
    );
  });

  it('calls tournament, match report, dispute resolution, and health endpoints', async () => {
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(jsonResponse({ tournaments: [] }))
      .mockResolvedValueOnce(
        jsonResponse(
          {
            tournament: {
              id: 't-1',
              name: 'Open Cup',
              sport: 'Padel',
              format: 'single_elimination',
              num_groups: 0,
              k_factor: 32,
              status: 'active',
              winner_id: '',
              created_at: '2026-11-26T00:00:00Z',
            },
            players: [],
            matches: [],
            standings: [],
            group_standings: {},
          },
          201,
        ),
      )
      .mockResolvedValueOnce(
        jsonResponse({
          tournament: { id: 't-1' },
          players: [],
          matches: [],
          standings: [],
          group_standings: {},
        }),
      )
      .mockResolvedValueOnce(
        jsonResponse({
          match: { id: 'm-1', status: 'reported' },
          advanced_match: null,
          rating_changes: [],
          tournament_status: 'active',
          tournament_winner_id: '',
        }),
      )
      .mockResolvedValueOnce(
        jsonResponse({
          match: { id: 'm-1', status: 'confirmed' },
          advanced_match: null,
          rating_changes: [],
          tournament_status: 'completed',
          tournament_winner_id: 'p-1',
        }),
      )
      .mockResolvedValueOnce(jsonResponse({ status: 'ok' }));

    const api = createApiClient('http://localhost:8080', fetchMock);

    expect(await api.listTournaments()).toEqual([]);
    await api.createTournament({
      name: 'Open Cup',
      sport: 'Padel',
      format: 'single_elimination',
      player_ids: ['p-1', 'p-2'],
      k_factor: 32,
      seed_by_elo: true,
    });
    expect(fetchMock).toHaveBeenNthCalledWith(2, 'http://localhost:8080/api/v1/tournaments', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        name: 'Open Cup',
        sport: 'Padel',
        format: 'single_elimination',
        player_ids: ['p-1', 'p-2'],
        k_factor: 32,
        seed_by_elo: true,
      }),
    });

    await api.getTournamentDetail('t/1');
    expect(fetchMock).toHaveBeenNthCalledWith(3, 'http://localhost:8080/api/v1/tournaments/t%2F1', {
      method: 'GET',
    });

    await api.reportMatchResult('t-1', 'm-1', {
      reporter_id: 'p-1',
      score_a: 2,
      score_b: 1,
    });
    expect(fetchMock).toHaveBeenNthCalledWith(
      4,
      'http://localhost:8080/api/v1/tournaments/t-1/matches/m-1/report',
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ reporter_id: 'p-1', score_a: 2, score_b: 1 }),
      },
    );

    await api.resolveMatchDispute('t-1', 'm-1', { score_a: 2, score_b: 0 });
    expect(fetchMock).toHaveBeenNthCalledWith(
      5,
      'http://localhost:8080/api/v1/tournaments/t-1/matches/m-1/resolve',
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ score_a: 2, score_b: 0 }),
      },
    );

    expect(await api.getHealth()).toEqual({ status: 'ok' });
    expect(fetchMock).toHaveBeenNthCalledWith(6, 'http://localhost:8080/healthz', {
      method: 'GET',
    });
  });

  it('unwraps structured API errors into ApiClientError', async () => {
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValueOnce(
      jsonResponse(
        {
          error: {
            code: 'conflict',
            message: 'player handle already exists',
          },
        },
        409,
      ),
    );

    const api = createApiClient('http://localhost:8080', fetchMock);

    await expect(
      api.createPlayer({ handle: 'alice', name: 'Alice' }),
    ).rejects.toMatchObject({
      name: 'ApiClientError',
      status: 409,
      code: 'conflict',
      message: 'player handle already exists',
    } satisfies Partial<ApiClientError>);
  });

  it('supports listSports and optional sport query filters on leaderboard and profile', async () => {
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(jsonResponse({ sports: ['football 5', 'padel'] }))
      .mockResolvedValueOnce(jsonResponse({ entries: [] }))
      .mockResolvedValueOnce(
        jsonResponse({
          rank: 1,
          player: {
            id: 'p-1',
            handle: 'alice_1',
            name: 'Alice',
            elo: 1216,
            created_at: '2026-11-26T00:00:00Z',
          },
          stats: { played: 1, wins: 1, draws: 0, losses: 0, win_rate: 1 },
          sport_ratings: [
            {
              sport: 'football 5',
              elo: 1216,
              stats: { played: 1, wins: 1, draws: 0, losses: 0, win_rate: 1 },
            },
          ],
          rating_history: [],
        }),
      );

    const api = createApiClient('http://localhost:8080', fetchMock);

    expect(await api.listSports()).toEqual(['football 5', 'padel']);
    expect(fetchMock).toHaveBeenNthCalledWith(1, 'http://localhost:8080/api/v1/sports', {
      method: 'GET',
    });

    expect(await api.getLeaderboard('football 5')).toEqual([]);
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      'http://localhost:8080/api/v1/leaderboard?sport=football%205',
      { method: 'GET' },
    );

    const profile = await api.getPublicProfile('alice_1', 'football 5');
    expect(profile.sport_ratings).toHaveLength(1);
    expect(fetchMock).toHaveBeenNthCalledWith(
      3,
      'http://localhost:8080/api/v1/profiles/alice_1?sport=football%205',
      { method: 'GET' },
    );
  });

  it('supports createTeam, listTeams with sport query, and team tournaments', async () => {
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(
        jsonResponse(
          {
            id: 'tm-1',
            name: 'Duo A',
            elo: 1250,
            members: [],
            created_at: '2026-11-26T00:00:00Z',
          },
          201,
        ),
      )
      .mockResolvedValueOnce(jsonResponse({ teams: [] }))
      .mockResolvedValueOnce(
        jsonResponse(
          {
            tournament: {
              id: 't-team',
              name: 'Doubles',
              sport: 'Padel',
              format: 'single_elimination',
              participant_type: 'team',
              update_member_elo: true,
              num_groups: 0,
              k_factor: 32,
              status: 'active',
              winner_id: '',
              created_at: '2026-11-26T00:00:00Z',
            },
            players: [],
            teams: [],
            matches: [],
            standings: [],
            group_standings: {},
          },
          201,
        ),
      );

    const api = createApiClient('http://localhost:8080', fetchMock);

    const team = await api.createTeam({ name: 'Duo A', member_ids: ['p-1', 'p-2'] });
    expect(team.id).toBe('tm-1');
    expect(fetchMock).toHaveBeenNthCalledWith(1, 'http://localhost:8080/api/v1/teams', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name: 'Duo A', member_ids: ['p-1', 'p-2'] }),
    });

    expect(await api.listTeams('padel')).toEqual([]);
    expect(fetchMock).toHaveBeenNthCalledWith(2, 'http://localhost:8080/api/v1/teams?sport=padel', {
      method: 'GET',
    });

    await api.createTournament({
      name: 'Doubles',
      sport: 'Padel',
      format: 'single_elimination',
      team_ids: ['tm-1', 'tm-2'],
      update_member_elo: true,
      seed_by_elo: true,
    });
    expect(fetchMock).toHaveBeenNthCalledWith(3, 'http://localhost:8080/api/v1/tournaments', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        name: 'Doubles',
        sport: 'Padel',
        format: 'single_elimination',
        team_ids: ['tm-1', 'tm-2'],
        update_member_elo: true,
        seed_by_elo: true,
      }),
    });
  });
});
