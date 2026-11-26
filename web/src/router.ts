export type AppRoute =
  | { page: 'tournaments' }
  | { page: 'tournament'; id: string }
  | { page: 'leaderboard' }
  | { page: 'profile'; handle: string };

function safeDecode(segment: string): string {
  try {
    return decodeURIComponent(segment);
  } catch {
    return segment;
  }
}

export function parseHashRoute(hash: string): AppRoute {
  const cleaned = hash.replace(/^#\/?/, '').replace(/\/+$/, '');
  if (!cleaned) {
    return { page: 'tournaments' };
  }

  const parts = cleaned.split('/');
  if (parts[0] === 'leaderboard' && parts.length === 1) {
    return { page: 'leaderboard' };
  }
  if (parts[0] === 'tournaments' && parts.length === 2 && parts[1]) {
    const id = safeDecode(parts[1]);
    return id ? { page: 'tournament', id } : { page: 'tournaments' };
  }
  if (parts[0] === 'profiles' && parts.length === 2 && parts[1]) {
    const handle = safeDecode(parts[1]);
    return handle ? { page: 'profile', handle } : { page: 'tournaments' };
  }

  return { page: 'tournaments' };
}

export function routeToHash(route: AppRoute): string {
  switch (route.page) {
    case 'tournaments':
      return '#/tournaments';
    case 'tournament':
      return `#/tournaments/${encodeURIComponent(route.id)}`;
    case 'leaderboard':
      return '#/leaderboard';
    case 'profile':
      return `#/profiles/${encodeURIComponent(route.handle)}`;
  }
}
