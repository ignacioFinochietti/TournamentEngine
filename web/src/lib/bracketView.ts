import type { Match, TournamentFormat } from '../types/api';

export interface RoundColumn {
  round: number;
  label: string;
  matches: Match[];
}

export interface GroupBucket {
  group: string;
  matches: Match[];
}

export interface MatchActions {
  canReport: boolean;
  availableReporters: string[];
  pendingReporterId: string | null;
  canResolveDispute: boolean;
}

function roundLabel(round: number, maxRound: number, format: TournamentFormat): string {
  if (format !== 'single_elimination') {
    return `Round ${round}`;
  }
  const remaining = maxRound - round;
  if (remaining === 0) {
    return 'Final';
  }
  if (remaining === 1) {
    return 'Semifinals';
  }
  if (remaining === 2) {
    return 'Quarterfinals';
  }
  return `Round ${round}`;
}

export function groupMatchesByRound(matches: Match[], format: TournamentFormat): RoundColumn[] {
  if (matches.length === 0) {
    return [];
  }

  const byRound = new Map<number, Match[]>();
  let maxRound = 0;

  for (const match of matches) {
    if (match.round > maxRound) {
      maxRound = match.round;
    }
    const list = byRound.get(match.round);
    if (list) {
      list.push(match);
    } else {
      byRound.set(match.round, [match]);
    }
  }

  return Array.from(byRound.entries())
    .sort(([a], [b]) => a - b)
    .map(([round, roundMatches]) => ({
      round,
      label: roundLabel(round, maxRound, format),
      matches: [...roundMatches].sort(
        (a, b) => a.position - b.position || a.id.localeCompare(b.id),
      ),
    }));
}

export function groupMatchesByGroup(matches: Match[]): GroupBucket[] {
  const byGroup = new Map<string, Match[]>();

  for (const match of matches) {
    const key = match.group || 'Group';
    const list = byGroup.get(key);
    if (list) {
      list.push(match);
    } else {
      byGroup.set(key, [match]);
    }
  }

  return Array.from(byGroup.entries())
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([group, groupMatches]) => ({
      group,
      matches: [...groupMatches].sort(
        (a, b) => a.round - b.round || a.position - b.position || a.id.localeCompare(b.id),
      ),
    }));
}

export function getMatchActions(match: Match): MatchActions {
  if (match.is_bye || !match.player_a || !match.player_b) {
    return {
      canReport: false,
      availableReporters: [],
      pendingReporterId: null,
      canResolveDispute: false,
    };
  }

  if (match.status === 'scheduled') {
    return {
      canReport: true,
      availableReporters: [match.player_a, match.player_b],
      pendingReporterId: null,
      canResolveDispute: false,
    };
  }

  if (match.status === 'reported') {
    const availableReporters = [match.player_a, match.player_b].filter(
      (id) => id !== match.reported_by,
    );
    return {
      canReport: availableReporters.length > 0,
      availableReporters,
      pendingReporterId: match.reported_by || null,
      canResolveDispute: false,
    };
  }

  if (match.status === 'disputed') {
    return {
      canReport: false,
      availableReporters: [],
      pendingReporterId: null,
      canResolveDispute: true,
    };
  }

  return {
    canReport: false,
    availableReporters: [],
    pendingReporterId: null,
    canResolveDispute: false,
  };
}

export function formatDelta(delta: number): string {
  if (delta > 0) {
    return `+${delta}`;
  }
  return String(delta);
}

export function formatWinRate(rate: number): string {
  return `${(rate * 100).toFixed(1)}%`;
}
