import { useEffect, useState } from 'react';
import { apiClient } from './api/client';
import { Header } from './components/Header';
import { LeaderboardPage } from './pages/LeaderboardPage';
import { PlayerProfilePage } from './pages/PlayerProfilePage';
import { TournamentDetailPage } from './pages/TournamentDetailPage';
import { TournamentsPage } from './pages/TournamentsPage';
import { parseHashRoute, type AppRoute } from './router';

export function App() {
  const [route, setRoute] = useState<AppRoute>(() => parseHashRoute(window.location.hash));
  const [apiOnline, setApiOnline] = useState<boolean | null>(null);

  useEffect(() => {
    const onHashChange = () => {
      setRoute(parseHashRoute(window.location.hash));
    };
    window.addEventListener('hashchange', onHashChange);
    return () => window.removeEventListener('hashchange', onHashChange);
  }, []);

  useEffect(() => {
    let active = true;
    const checkHealth = async () => {
      try {
        await apiClient.getHealth();
        if (active) {
          setApiOnline(true);
        }
      } catch {
        if (active) {
          setApiOnline(false);
        }
      }
    };
    void checkHealth();
    return () => {
      active = false;
    };
  }, [route]);

  return (
    <div className="app-shell">
      <Header route={route} apiBaseUrl={apiClient.baseUrl} apiOnline={apiOnline} />

      <main className="main-content">
        {apiOnline === false ? (
          <div className="banner banner-error">
            Cannot reach API server at <span className="code-inline">{apiClient.baseUrl}</span>.
            Start the Go API server with: <span className="code-inline">go run ./cmd/server</span>
          </div>
        ) : null}

        {route.page === 'tournaments' ? <TournamentsPage /> : null}
        {route.page === 'tournament' ? <TournamentDetailPage tournamentId={route.id} /> : null}
        {route.page === 'leaderboard' ? <LeaderboardPage /> : null}
        {route.page === 'profile' ? <PlayerProfilePage handle={route.handle} /> : null}
      </main>
    </div>
  );
}
