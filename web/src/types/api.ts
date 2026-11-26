export type TournamentFormat = 'single_elimination' | 'league' | 'groups';
export type TournamentStatus = 'active' | 'completed';
export type ParticipantType = 'individual' | 'team';
export type MatchStatus = 'scheduled' | 'reported' | 'confirmed' | 'disputed';
export type RatingOutcome = 'win' | 'loss' | 'draw';

export interface ApiErrorPayload {
  error: {
    code: string;
    message: string;
  };
}

export interface Player {
  id: string;
  handle: string;
  name: string;
  elo: number;
  created_at: string;
}

export interface CreatePlayerRequest {
  handle: string;
  name: string;
  initial_elo?: number;
}

export interface PlayerStats {
  played: number;
  wins: number;
  draws: number;
  losses: number;
  win_rate: number;
}

export interface LeaderboardEntry {
  rank: number;
  player: Player;
  stats: PlayerStats;
}

export interface RatingChange {
  player_id: string;
  opponent_id: string;
  match_id: string;
  rating_before: number;
  rating_after: number;
  delta: number;
  outcome: RatingOutcome;
  recorded_at: string;
}

export interface RatingHistoryEntry {
  id: number;
  tournament_id: string;
  sport: string;
  player_id: string;
  opponent_id: string;
  match_id: string;
  rating_before: number;
  rating_after: number;
  delta: number;
  outcome: RatingOutcome;
  recorded_at: string;
}

export interface SportRatingSummary {
  sport: string;
  elo: number;
  stats: PlayerStats;
}

export interface PlayerProfile {
  rank: number;
  player: Player;
  stats: PlayerStats;
  sport_ratings: SportRatingSummary[];
  rating_history: RatingHistoryEntry[];
}

export interface Team {
  id: string;
  name: string;
  elo: number;
  members: Player[];
  created_at: string;
}

export interface CreateTeamRequest {
  name: string;
  member_ids: string[];
}

export interface Tournament {
  id: string;
  name: string;
  sport: string;
  format: TournamentFormat;
  participant_type: ParticipantType;
  update_member_elo: boolean;
  num_groups: number;
  k_factor: number;
  status: TournamentStatus;
  winner_id: string;
  created_at: string;
}

export interface CreateTournamentRequest {
  name: string;
  sport: string;
  format: TournamentFormat;
  player_ids?: string[];
  team_ids?: string[];
  update_member_elo?: boolean;
  num_groups?: number;
  k_factor?: number;
  seed_by_elo?: boolean;
}

export interface Match {
  id: string;
  tournament_id: string;
  group: string;
  round: number;
  position: number;
  player_a: string;
  player_b: string;
  allow_draws: boolean;
  is_bye: boolean;
  status: MatchStatus;
  score_a: number;
  score_b: number;
  winner_id: string;
  reported_by: string;
  reported_score_a: number;
  reported_score_b: number;
  disputed_by: string;
  disputed_score_a: number;
  disputed_score_b: number;
  next_match_id: string;
  next_match_slot: string;
}

export interface Standing {
  player_id: string;
  group: string;
  played: number;
  wins: number;
  draws: number;
  losses: number;
  score_for: number;
  score_against: number;
  score_diff: number;
  points: number;
}

export interface TournamentDetail {
  tournament: Tournament;
  players: Player[];
  teams: Team[];
  matches: Match[];
  standings: Standing[];
  group_standings: Record<string, Standing[]>;
}

export interface ReportMatchRequest {
  reporter_id: string;
  score_a: number;
  score_b: number;
}

export interface ResolveDisputeRequest {
  score_a: number;
  score_b: number;
}

export interface MatchUpdateOutput {
  match: Match;
  advanced_match: Match | null;
  rating_changes: RatingChange[];
  tournament_status: TournamentStatus;
  tournament_winner_id: string;
}
