# Tournament Engine

Competitive tournament scheduling, match confirmation, automatic bracket advancement, and live Elo rating platform. Designed so mobile clients (Android/iOS) and external systems share a single authoritative API backed by a zero-dependency Go domain core.

## Architecture

- `domain/` — Zero-dependency pure Go package importable by other Go modules:
  - Single-elimination bracket generation with standard seeding and Round 1 byes
  - Round-robin league and snake-seeded group schedule generation
  - Match reporting state machine (`scheduled → reported → confirmed`, with `disputed` + organizer resolution)
  - Automatic winner promotion (`AdvanceWinner`) and league standings aggregation (`LeagueStandings`)
  - Zero-sum Elo rating calculation with per-match `RatingChange` history
- `internal/` *(Stage 2)* — Application use cases, transactional pure-Go SQLite persistence, and `net/http` REST API + OpenAPI contract (`api/openapi.yaml`)
- `web/` *(Stage 3)* — Lightweight React + Vite UI for brackets, standings, match reporting, and shareable player profiles

## Verification

Run the domain test suite and static analysis:

```bash
go test -v -cover ./...
go vet ./...
```
