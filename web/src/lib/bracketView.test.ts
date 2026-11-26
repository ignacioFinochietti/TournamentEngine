import { describe, expect, it } from 'vitest';
import type { Match } from '../types/api';
import {
  formatDelta,
  formatWinRate,
  getMatchActions,
  groupMatchesByGroup,
  groupMatchesByRound,
} from './bracketView';

function makeMatch(overrides: Partial<Match> = {}): Match {
  return {
    id: 'm-1',
    tournament_id: 't-1',
    group: '',
    round: 1,
    position: 1,
    player_a: 'p-1',
    player_b: 'p-2',
    allow_draws: false,
    is_bye: false,
    status: 'scheduled',
    score_a: 0,
    score_b: 0,
    winner_id: '',
    reported_by: '',
    reported_score_a: 0,
    reported_score_b: 0,
    disputed_by: '',
    disputed_score_a: 0,
    disputed_score_b: 0,
    next_match_id: '',
    next_match_slot: '',
    ...overrides,
  };
}

describe('bracketView helpers', () => {
  it('groups matches by round sorted by round and position with elimination labels', () => {
    const matches = [
      makeMatch({ id: 'm-f', round: 3, position: 1 }),
      makeMatch({ id: 'm-qf2', round: 1, position: 2 }),
      makeMatch({ id: 'm-sf1', round: 2, position: 1 }),
      makeMatch({ id: 'm-qf1', round: 1, position: 1 }),
    ];

    const singleElimRounds = groupMatchesByRound(matches, 'single_elimination');
    expect(singleElimRounds.map((r) => r.round)).toEqual([1, 2, 3]);
    expect(singleElimRounds.map((r) => r.label)).toEqual([
      'Quarterfinals',
      'Semifinals',
      'Final',
    ]);
    expect(singleElimRounds[0].matches.map((m) => m.id)).toEqual(['m-qf1', 'm-qf2']);

    const leagueRounds = groupMatchesByRound(matches, 'league');
    expect(leagueRounds.map((r) => r.label)).toEqual(['Round 1', 'Round 2', 'Round 3']);
  });

  it('groups matches alphabetically by group name', () => {
    const groups = groupMatchesByGroup([
      makeMatch({ id: 'm-b', group: 'B' }),
      makeMatch({ id: 'm-a', group: 'A' }),
    ]);

    expect(groups.map((g) => g.group)).toEqual(['A', 'B']);
    expect(groups[0].matches.map((m) => m.id)).toEqual(['m-a']);
  });

  it('derives accurate match action permissions by status', () => {
    expect(getMatchActions(makeMatch({ status: 'scheduled' }))).toEqual({
      canReport: true,
      availableReporters: ['p-1', 'p-2'],
      pendingReporterId: null,
      canResolveDispute: false,
    });

    expect(getMatchActions(makeMatch({ status: 'scheduled', player_b: '' }))).toEqual({
      canReport: false,
      availableReporters: [],
      pendingReporterId: null,
      canResolveDispute: false,
    });

    expect(getMatchActions(makeMatch({ status: 'scheduled', is_bye: true }))).toEqual({
      canReport: false,
      availableReporters: [],
      pendingReporterId: null,
      canResolveDispute: false,
    });

    expect(
      getMatchActions(makeMatch({ status: 'reported', reported_by: 'p-1' })),
    ).toEqual({
      canReport: true,
      availableReporters: ['p-2'],
      pendingReporterId: 'p-1',
      canResolveDispute: false,
    });

    expect(getMatchActions(makeMatch({ status: 'disputed' }))).toEqual({
      canReport: false,
      availableReporters: [],
      pendingReporterId: null,
      canResolveDispute: true,
    });

    expect(getMatchActions(makeMatch({ status: 'confirmed' }))).toEqual({
      canReport: false,
      availableReporters: [],
      pendingReporterId: null,
      canResolveDispute: false,
    });
  });

  it('formats rating deltas and win rates cleanly', () => {
    expect(formatDelta(16)).toBe('+16');
    expect(formatDelta(-12)).toBe('-12');
    expect(formatDelta(0)).toBe('0');

    expect(formatWinRate(0.6667)).toBe('66.7%');
    expect(formatWinRate(1)).toBe('100.0%');
    expect(formatWinRate(0)).toBe('0.0%');
  });
});
