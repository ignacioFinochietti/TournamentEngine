import { routeToHash, type AppRoute } from '../router';

interface HeaderProps {
  route: AppRoute;
  apiBaseUrl: string;
  apiOnline: boolean | null;
}

export function Header({ route, apiBaseUrl, apiOnline }: HeaderProps) {
  const tournamentsActive = route.page === 'tournaments' || route.page === 'tournament';
  const leaderboardActive = route.page === 'leaderboard' || route.page === 'profile';

  return (
    <header className="site-header">
      <div className="header-inner">
        <div className="row-wrap">
          <a href={routeToHash({ page: 'tournaments' })} className="brand">
            <span className="brand-mark" aria-hidden="true" />
            <span>Tournament Engine</span>
          </a>

          <nav className="nav-links" aria-label="Main navigation">
            <a
              href={routeToHash({ page: 'tournaments' })}
              className={`nav-link${tournamentsActive ? ' active' : ''}`}
            >
              Tournaments
            </a>
            <a
              href={routeToHash({ page: 'leaderboard' })}
              className={`nav-link${leaderboardActive ? ' active' : ''}`}
            >
              Leaderboard
            </a>
          </nav>
        </div>

        <div className="header-meta">
          <a
            href={`${apiBaseUrl}/api/v1/openapi.yaml`}
            target="_blank"
            rel="noreferrer"
            className="nav-link"
          >
            OpenAPI Spec
          </a>
          <span
            className={`health-pill ${apiOnline === false ? 'offline' : 'online'}`}
            title={`API Base URL: ${apiBaseUrl}`}
          >
            <span className="health-dot" aria-hidden="true" />
            {apiOnline === null ? 'Checking API...' : apiOnline ? 'API Online' : 'API Offline'}
          </span>
        </div>
      </div>
    </header>
  );
}
