# Tournament Engine

Competitive tournament scheduling, match confirmation, automatic bracket advancement, and live Elo rating platform. Designed so mobile clients (Android/iOS) and external systems share a single authoritative API backed by a zero-dependency Go domain core.

## Architecture

- `domain/` — Zero-dependency pure Go package importable by other Go modules:
  - Single-elimination bracket generation with standard seeding and Round 1 byes
  - Round-robin league and snake-seeded group schedule generation
  - Match reporting state machine (`scheduled → reported → confirmed`, with `disputed` + organizer resolution)
  - Automatic winner promotion (`AdvanceWinner`) and league standings aggregation (`LeagueStandings`)
  - Zero-sum Elo rating calculation with per-match `RatingChange` history
- `internal/app/` — Application use cases and repository/transaction ports (`Store`, `Repository`)
- `internal/storage/sqlite/` — Pure-Go SQLite persistence (`modernc.org/sqlite`, zero CGO) running match confirmation, winner promotion, Elo updates, and rating history inside a single atomic SQL transaction
- `internal/httpapi/` & `api/openapi.yaml` — Standard-library `net/http` REST API and embedded OpenAPI 3.1 contract
- `cmd/server/` — Runnable API server entrypoint
- `web/` *(Stage 3)* — Lightweight React + Vite UI for brackets, standings, match reporting, and shareable player profiles

## Running the API Server

```bash
go run ./cmd/server
```

Environment variables:

- `ADDR` — HTTP listen address (default `:8080`)
- `DB_PATH` — SQLite database file path (default `./tournament-engine.db`)

## REST API & OpenAPI Contract

Full OpenAPI 3.1 specification: [api/openapi.yaml](api/openapi.yaml) (also served live at `GET /api/v1/openapi.yaml`).

- `GET /healthz` — Service health probe
- `GET /api/v1/openapi.yaml` — OpenAPI 3.1 contract
- `POST /api/v1/players`, `GET /api/v1/players`, `GET /api/v1/players/{id}` — Player registration & lookup
- `GET /api/v1/profiles/{handle}` — Shareable public player profile (rank, record, Elo history)
- `GET /api/v1/leaderboard` — Live global Elo rankings
- `POST /api/v1/tournaments`, `GET /api/v1/tournaments`, `GET /api/v1/tournaments/{id}` — Tournament scheduling, matches & standings
- `POST /api/v1/tournaments/{id}/matches/{matchId}/report` — Participant score submission / mutual confirmation / dispute
- `POST /api/v1/tournaments/{id}/matches/{matchId}/resolve` — Organizer dispute resolution

## Verification

Run the test suite and static analysis:

```bash
go test -count=1 -v -cover ./...
go vet ./...
```
