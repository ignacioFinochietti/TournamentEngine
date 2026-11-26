import type {
  ApiErrorPayload,
  CreatePlayerRequest,
  CreateTournamentRequest,
  LeaderboardEntry,
  MatchUpdateOutput,
  Player,
  PlayerProfile,
  ReportMatchRequest,
  ResolveDisputeRequest,
  Team,
  CreateTeamRequest,
  Tournament,
  TournamentDetail,
} from '../types/api';

const DEFAULT_API_BASE_URL = 'http://localhost:8080';

export class ApiClientError extends Error {
  readonly status: number;
  readonly code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.name = 'ApiClientError';
    this.status = status;
    this.code = code;
  }
}

export function normalizeBaseUrl(raw?: string): string {
  const trimmed = raw?.trim();
  if (!trimmed) {
    return DEFAULT_API_BASE_URL;
  }
  return trimmed.replace(/\/+$/, '');
}

function readEnvBaseUrl(): string {
  const meta = import.meta as { env?: { VITE_API_BASE_URL?: string } };
  return normalizeBaseUrl(meta.env?.VITE_API_BASE_URL);
}

export interface ApiClient {
  baseUrl: string;
  getHealth(): Promise<{ status: string }>;
  listPlayers(): Promise<Player[]>;
  createPlayer(input: CreatePlayerRequest): Promise<Player>;
  listTeams(sport?: string): Promise<Team[]>;
  createTeam(input: CreateTeamRequest): Promise<Team>;
  listSports(): Promise<string[]>;
  getLeaderboard(sport?: string): Promise<LeaderboardEntry[]>;
  getPublicProfile(handle: string, sport?: string): Promise<PlayerProfile>;
  listTournaments(): Promise<Tournament[]>;
  createTournament(input: CreateTournamentRequest): Promise<TournamentDetail>;
  getTournamentDetail(id: string): Promise<TournamentDetail>;
  reportMatchResult(
    tournamentId: string,
    matchId: string,
    input: ReportMatchRequest,
  ): Promise<MatchUpdateOutput>;
  resolveMatchDispute(
    tournamentId: string,
    matchId: string,
    input: ResolveDisputeRequest,
  ): Promise<MatchUpdateOutput>;
}

export function createApiClient(
  baseUrl: string = readEnvBaseUrl(),
  fetchFn: typeof fetch = (...args) => globalThis.fetch(...args),
): ApiClient {
  const normalizedBase = normalizeBaseUrl(baseUrl);

  async function request<T>(path: string, method: 'GET' | 'POST', body?: unknown): Promise<T> {
    const init: RequestInit =
      method === 'POST'
        ? {
            method,
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(body),
          }
        : { method };

    const res = await fetchFn(`${normalizedBase}${path}`, init);

    if (!res.ok) {
      let code = 'request_failed';
      let message = `HTTP ${res.status}`;
      try {
        const payload = (await res.json()) as Partial<ApiErrorPayload>;
        if (payload.error?.code) {
          code = payload.error.code;
        }
        if (payload.error?.message) {
          message = payload.error.message;
        }
      } catch {
        // Ignore non-JSON error payloads and fall back to status text.
      }
      throw new ApiClientError(res.status, code, message);
    }

    return (await res.json()) as T;
  }

  return {
    baseUrl: normalizedBase,

    getHealth() {
      return request<{ status: string }>('/healthz', 'GET');
    },

    async listPlayers() {
      const data = await request<{ players: Player[] }>('/api/v1/players', 'GET');
      return data.players;
    },

    createPlayer(input) {
      return request<Player>('/api/v1/players', 'POST', input);
    },

    async listTeams(sport) {
      const trimmed = sport?.trim();
      const query = trimmed ? `?sport=${encodeURIComponent(trimmed)}` : '';
      const data = await request<{ teams: Team[] }>(`/api/v1/teams${query}`, 'GET');
      return data.teams;
    },

    createTeam(input) {
      return request<Team>('/api/v1/teams', 'POST', input);
    },

    async listSports() {
      const data = await request<{ sports: string[] }>('/api/v1/sports', 'GET');
      return data.sports;
    },

    async getLeaderboard(sport) {
      const trimmed = sport?.trim();
      const query = trimmed ? `?sport=${encodeURIComponent(trimmed)}` : '';
      const data = await request<{ entries: LeaderboardEntry[] }>(
        `/api/v1/leaderboard${query}`,
        'GET',
      );
      return data.entries;
    },

    getPublicProfile(handle, sport) {
      const trimmed = sport?.trim();
      const query = trimmed ? `?sport=${encodeURIComponent(trimmed)}` : '';
      return request<PlayerProfile>(
        `/api/v1/profiles/${encodeURIComponent(handle)}${query}`,
        'GET',
      );
    },

    async listTournaments() {
      const data = await request<{ tournaments: Tournament[] }>('/api/v1/tournaments', 'GET');
      return data.tournaments;
    },

    createTournament(input) {
      return request<TournamentDetail>('/api/v1/tournaments', 'POST', input);
    },

    getTournamentDetail(id) {
      return request<TournamentDetail>(`/api/v1/tournaments/${encodeURIComponent(id)}`, 'GET');
    },

    reportMatchResult(tournamentId, matchId, input) {
      return request<MatchUpdateOutput>(
        `/api/v1/tournaments/${encodeURIComponent(tournamentId)}/matches/${encodeURIComponent(matchId)}/report`,
        'POST',
        input,
      );
    },

    resolveMatchDispute(tournamentId, matchId, input) {
      return request<MatchUpdateOutput>(
        `/api/v1/tournaments/${encodeURIComponent(tournamentId)}/matches/${encodeURIComponent(matchId)}/resolve`,
        'POST',
        input,
      );
    },
  };
}

export const apiClient = createApiClient();
