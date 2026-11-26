import { describe, expect, it } from 'vitest';
import { parseHashRoute, routeToHash } from './router';

describe('hash router', () => {
  it('routes empty or root hashes to tournaments', () => {
    expect(parseHashRoute('')).toEqual({ page: 'tournaments' });
    expect(parseHashRoute('#')).toEqual({ page: 'tournaments' });
    expect(parseHashRoute('#/')).toEqual({ page: 'tournaments' });
    expect(parseHashRoute('#/tournaments')).toEqual({ page: 'tournaments' });
  });

  it('parses tournament detail routes and decodes IDs', () => {
    expect(parseHashRoute('#/tournaments/t-123')).toEqual({
      page: 'tournament',
      id: 't-123',
    });
    expect(parseHashRoute('#/tournaments/copa%20verano')).toEqual({
      page: 'tournament',
      id: 'copa verano',
    });
  });

  it('parses leaderboard and profile routes', () => {
    expect(parseHashRoute('#/leaderboard')).toEqual({ page: 'leaderboard' });
    expect(parseHashRoute('#/profiles/alice_1')).toEqual({
      page: 'profile',
      handle: 'alice_1',
    });
    expect(parseHashRoute('#/profiles/player%2D2')).toEqual({
      page: 'profile',
      handle: 'player-2',
    });
  });

  it('falls back to tournaments for unknown routes', () => {
    expect(parseHashRoute('#/unknown/path')).toEqual({ page: 'tournaments' });
    expect(parseHashRoute('#/tournaments/')).toEqual({ page: 'tournaments' });
    expect(parseHashRoute('#/profiles/')).toEqual({ page: 'tournaments' });
  });

  it('serializes routes back to hashes with proper encoding', () => {
    expect(routeToHash({ page: 'tournaments' })).toBe('#/tournaments');
    expect(routeToHash({ page: 'tournament', id: 't 1' })).toBe('#/tournaments/t%201');
    expect(routeToHash({ page: 'leaderboard' })).toBe('#/leaderboard');
    expect(routeToHash({ page: 'profile', handle: 'alice_1' })).toBe('#/profiles/alice_1');
  });
});
