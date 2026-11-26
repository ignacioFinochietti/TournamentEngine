import { routeToHash } from '../router';
import type { Player, Standing, Team } from '../types/api';

interface StandingsTableProps {
  standings: Standing[];
  playersById: Map<string, Player>;
  teamsById?: Map<string, Team>;
  title?: string;
}

export function StandingsTable({ standings, playersById, teamsById, title }: StandingsTableProps) {
  return (
    <div className="card">
      {title ? <h3 className="card-title">{title}</h3> : null}
      {standings.length === 0 ? (
        <p className="muted">No standings calculated yet.</p>
      ) : (
        <div className="table-wrap">
          <table className="data-table">
            <thead>
              <tr>
                <th>#</th>
                <th>{teamsById && teamsById.size > 0 ? 'Team' : 'Player'}</th>
                <th className="num-col">P</th>
                <th className="num-col">W</th>
                <th className="num-col">D</th>
                <th className="num-col">L</th>
                <th className="num-col">GF</th>
                <th className="num-col">GA</th>
                <th className="num-col">GD</th>
                <th className="num-col">Pts</th>
              </tr>
            </thead>
            <tbody>
              {standings.map((row, idx) => {
                const team = teamsById?.get(row.player_id);
                const player = playersById.get(row.player_id);
                return (
                  <tr key={row.player_id}>
                    <td>{idx + 1}</td>
                    <td>
                      {team ? (
                        <div className="row-wrap">
                          <strong>{team.name}</strong>
                          <span className="muted">
                            ({team.members.map((m) => `@${m.handle}`).join(', ')})
                          </span>
                        </div>
                      ) : player ? (
                        <div className="row-wrap">
                          <strong>{player.name}</strong>
                          <a href={routeToHash({ page: 'profile', handle: player.handle })}>
                            @{player.handle}
                          </a>
                        </div>
                      ) : (
                        <span className="code-inline">{row.player_id}</span>
                      )}
                    </td>
                    <td className="num-col">{row.played}</td>
                    <td className="num-col">{row.wins}</td>
                    <td className="num-col">{row.draws}</td>
                    <td className="num-col">{row.losses}</td>
                    <td className="num-col">{row.score_for}</td>
                    <td className="num-col">{row.score_against}</td>
                    <td className="num-col">{row.score_diff}</td>
                    <td className="num-col">
                      <strong>{row.points}</strong>
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
