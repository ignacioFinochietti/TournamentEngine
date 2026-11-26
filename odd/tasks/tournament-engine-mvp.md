Objective: Tournament Engine MVP: pure Go domain core, transactional SQLite + REST/OpenAPI API, lightweight React/Vite UI | Branch: feat/tournament-engine-mvp | Delivery: ask-on-risk (forecast ~1,500 authored lines across 3 stages)
Test runner: go test -v -cover ./... & go vet ./... (-race unavailable on Windows without gcc) | Engram mirror: pending (Engram MCP unavailable in this session)

## Specs

- **S1 — Generador de llaves / formatos**: "Arma eliminación directa (manejando byes cuando la cantidad de jugadores no es potencia de 2) o formato liga/grupos."
- **S2 — Máquina de estados del partido**: "scheduled → reported → confirmed (con estado disputed si un jugador carga un resultado distinto al otro)."
  - Assumption: An organizer `ResolveDispute` operation transitions `disputed → confirmed` with authoritative scores so brackets cannot deadlock.
- **S3 — Avance automático de bracket**: "Al confirmarse un partido, en la misma transacción se promueve al ganador a la ronda siguiente y se actualiza su ranking sin tocar nada a mano."
  - Stage 1 delivers pure deterministic `AdvanceWinner` and `CalculateElo` primitives; Stage 2 wraps them inside a single SQLite transaction.
- **S4 — Cálculo de ranking real**: "Fórmula Elo (o DOTS/Wilks si lo llevás a gimnasio) con historial de variación por partido y perfil público compartible por jugador."
  - Stage 1 implements pure Elo rating math and per-match `RatingChange` history; Stage 2/3 expose the public player profile.
- **S5 — API REST + contrato OpenAPI + persistencia (Etapa 2)**: "la app, la estoy haciendo nativa para Android / ios, pero me gustaria tener algo que ademas tenga la logica para incorporarlo a otros sistemas" (Go + pure-Go SQLite transactional store + stdlib `net/http` REST API + `api/openapi.yaml` contract).
- **S6 — Web UI liviana (Etapa 3)**: React + Vite UI for brackets/standings, match result reporting & confirmation, live Elo leaderboard, and shareable public player profile.
- **S7 — Separación de Elo por deporte**: "Podriamos sumar una por separacion de deporte por las dudas" (independent per-sport Elo ratings stored in `player_sport_ratings`, sport-isolated tournament seeding & match rating updates, `GET /api/v1/sports`, `?sport=` filtering on leaderboard and public player profile, and per-sport breakdown on player profile UI while preserving backwards-compatible global Elo).
- **S8 — Equipos con seeding por Elo individual y propagación condicional**: "Tambien si por ejemplo es un equipo en el cual ya existe un Elo individual, se tenga en cuenta para el posicionamiento del equipo" / "Si esta persona tiene ELO en ese deporte, lo deberia de modificar, caso contrario, no seria necesario. Tambien puede ser una opcion a la hora de crear el torneo" (first-class teams composed of players whose effective sport Elo averages member sport ratings for seeding, tournament option `update_member_elo` defaulting to `true`, and conditional member Elo updates strictly for members who already hold a rating in that sport).
- **Explicit Non-Goals (v2)**: Matchmaking queue by Elo, seasons with soft reset and medals, real-time brackets via SSE/WebSockets, WhatsApp/Discord webhooks, full auth/OAuth.

## Tasks

- `T1` (`S4`, route: `inline` — single coherent domain package, sequential shared types, status: `done`, commit: `768f377`) — Pure Elo rating calculator & per-match history (`domain/types.go`, `domain/errors.go`, `domain/elo.go`, `domain/elo_test.go`)
- `T2` (`S2`, route: `inline` — single coherent domain package, sequential shared types, status: `done`, commit: `dcbd466`) — Match reporting state machine & dispute resolution (`domain/match.go`, `domain/match_test.go`)
- `T3` (`S1, S3`, route: `inline` — single coherent domain package, sequential shared types, status: `done`, commit: `d8c05a8`) — Single-elimination with byes, league/group generators, automatic bracket advancement & standings (`domain/bracket.go`, `domain/bracket_test.go`, `README.md`)
- `T4` (`S3, S4, S5`, route: `inline`, status: `done`, commit: `2a20b37`) — Stage 2: Transactional pure-Go SQLite repository & application use cases (`go.mod`, `go.sum`, `internal/app/*`, `internal/storage/sqlite/*`)
- `T5` (`S4, S5`, route: `inline`, status: `done`, commit: `f830033`) — Stage 2: Stdlib `net/http` REST API & `api/openapi.yaml` contract (`api/*`, `internal/httpapi/*`, `cmd/server/main.go`, `README.md`)
- `T6` (`S6`, route: `inline`, status: `done`, commit: `3ecbe7d, 5e99473`) — Stage 3: Lightweight React + Vite UI (`web/*`, `README.md`)
- `T7` (`S7`, route: `inline`, status: `done`, commit: `438ee02, 1299d38`) — Independent per-sport Elo ratings, API filtering, and UI sport breakdown (`internal/app/*`, `internal/storage/sqlite/*`, `internal/httpapi/*`, `api/openapi.yaml`, `web/*`, `README.md`)
- `T8` (`S8`, route: `inline`, status: `done`, commit: `81a87d9, e0b4178, 3a62d66`) — Team entities, member sport-Elo seeding, conditional member Elo updates, and Web UI (`internal/app/*`, `internal/storage/sqlite/*`, `internal/httpapi/*`, `api/openapi.yaml`, `web/*`, `README.md`)

## Log

- **L1 (2026-11-26)** — Original user request:
  > Me gustaria desarrollar este proyecto: Qué es (MVP de ~8 horas)
  >
  > Una plataforma (API + UI limpia) para crear torneos de fútbol 5, pádel, gaming —o incluso enchufarla después como módulo competitivo en tu app de récords de gimnasio— con armado automático de llaves, carga de resultados y tabla de ranking en vivo.
  >
  > El núcleo técnico (por qué suma fuerte en portfolio)
  > Generador de llaves / formatos: Arma eliminación directa (manejando byes cuando la cantidad de jugadores no es potencia de 2) o formato liga/grupos.
  > Máquina de estados del partido: scheduled → reported → confirmed (con estado disputed si un jugador carga un resultado distinto al otro).
  > Avance automático de bracket: Al confirmarse un partido, en la misma transacción se promueve al ganador a la ronda siguiente y se actualiza su ranking sin tocar nada a mano.
  > Cálculo de ranking real: Fórmula Elo (o DOTS/Wilks si lo llevás a gimnasio) con historial de variación por partido y perfil público compartible por jugador.
  > Cómo escala en v2
  > Matchmaking automático por cola según Elo.
  > Temporadas (seasons) con soft reset y medallas.
  > Bracket en tiempo real con SSE/WebSockets.
  > Webhooks/bot a WhatsApp o Discord cuando te toca jugar.
  >
  > (Tip para esa otra sesión: arrancá escribiendo el generador de brackets y el cálculo de Elo en una carpeta domain/ pura con tests unitarios antes de tocar la base o la UI — en 2 horas tenés probado todo el corazón).
  >
  > Esto viene de otra conversaion

- **L2 (2026-11-26)** — Mobile / multi-system integration constraint:
  > Mira, la app, la estoy haciendo nativa para Android / ios, pero me gustaria tener algo que ademas tenga la logica para incorporarlo a otros sistemas

- **L3 (2026-11-26)** — Architecture choice & workflow confirmation:
  > Creo que me cierra mas el 2
  > Dale, aplicamos gentle ia?
  - Decision: Go pure `domain/` + transactional SQLite + stdlib `net/http` + `api/openapi.yaml` + lightweight React/Vite UI, executed under ODD (Gentle AI) with TDD and work-unit commits on `feat/tournament-engine-mvp`.

- **T1 Evidence (2026-11-26)**:
  - RED: `go test ./domain` failed to compile (`undefined: ExpectedScore`, `OutcomeFromScore`, `DefaultKFactor`).
  - GREEN: Implemented `domain/types.go`, `domain/errors.go`, `domain/elo.go` (zero-sum integer rounding with `math.Round` + `deltaB = -deltaA`).
  - Verified: `go test -v ./domain` PASS (5 tests, 19 subtests, 0 failures) & `go vet ./...` PASS (exit 0). Commit: `768f377`. Risk: `none`.

- **T2 Evidence (2026-11-26)**:
  - RED: `go test ./domain` failed to compile (`undefined: ReportResult`, `ResolveDispute`).
  - GREEN: Implemented `domain/match.go` and match sentinel errors in `domain/errors.go` covering `scheduled → reported → confirmed / disputed` and `ResolveDispute`.
  - Verified: `go test -v ./domain` PASS (9 tests, 43 subtests total across `elo_test.go` and `match_test.go`, 0 failures) & `go vet ./...` PASS (exit 0). Commit: `dcbd466`. Risk: `none`.

- **T3 Evidence (2026-11-26)**:
  - RED: `go test ./domain` failed to compile (`undefined: GenerateSingleElimination`, `AdvanceWinner`).
  - GREEN: Implemented `domain/bracket.go`, bracket/league sentinel errors in `domain/errors.go`, and `README.md`.
  - Verified: `go test -v -cover ./...` PASS (`tournament-engine/domain`, 15 top-level tests / 71 subtests, 94.3% statement coverage) & `go vet ./...` PASS (exit 0). Commit: `d8c05a8`. Stage 1 Risk: `none` (pure greenfield zero-dependency domain package with unit tests; no persisted data, auth/security, external consumers, concurrency, or environment/deploy changes).
  - Stage 1 running authored lines on `feat/tournament-engine-mvp` (diff vs `main` at `d8c05a8`): 1,891 insertions across 10 files (Stage 1 complete; Stage 2 `T4`–`T5` and Stage 3 `T6` pending user go-ahead).

- **T4 Evidence (2026-11-26)**:
  - Dependency: Added `modernc.org/sqlite v1.63.0` (`go.mod` / `go.sum`, zero CGO).
  - RED: `go test ./internal/app` (`undefined: Service`) and `go test ./internal/storage/sqlite` (`no non-test Go files`).
  - GREEN: Implemented `internal/app/{errors,models,store,service}.go` and `internal/storage/sqlite/{schema.sql,store.go}` with atomic SQL transactions (`InTx` wrapping match confirmation + `AdvanceWinner` + `CalculateElo` + `rating_history` + tournament completion).
  - Verified: `go test -count=1 -v -cover ./domain ./internal/app ./internal/storage/sqlite` PASS (`domain` 94.3%, `internal/app` 75.0%, `internal/storage/sqlite` 73.5%, including explicit `TestAtomicTransactionRollbackOnAdvanceConflict`) & `go vet ./...` PASS (exit 0). Commit: `2a20b37`. Risk: `item 5 (new external Go dependency modernc.org/sqlite)` — independent read-only verifier runs at Stage 2 closure.

- **T5 Evidence (2026-11-26)**:
  - RED: `go test ./internal/httpapi` failed (`no non-test Go files`).
  - GREEN: Implemented `api/openapi.yaml`, `api/spec.go`, `internal/httpapi/{server,handlers}.go`, `cmd/server/main.go`, and updated `README.md`.
  - Verified: `go test -count=1 -cover ./...` PASS (`domain` 94.3%, `internal/app` 75.0%, `internal/httpapi` 88.4%, `internal/storage/sqlite` 73.5%), `go vet ./...` PASS (exit 0), and `go build ./cmd/server` PASS (exit 0). Commit: `f830033`. Note: standalone binary launch via `Start-Process` and loopback TCP `connectex` inside `httptest.NewServer` were blocked by Windows Application Control / sandbox socket isolation, so live TCP socket binding was skipped and HTTP end-to-end tests exercise `httpapi.NewHandler` + real SQLite via `httptest.ResponseRecorder`. Risk: `none` beyond `T4` item 5.

- **Stage 2 Independent Verification (2026-11-26)**:
  - Verifier (`research`, read-only, diff `d451663..f830033`): **S3 PASS**, **S4 PASS**, **S5 PASS**, `Blockers: none`; `domain/` untouched (`0` files changed, stdlib-only imports); `CGO_ENABLED=0 go test -mod=readonly -count=1 ./...`, `CGO_ENABLED=0 go vet ./...`, and `CGO_ENABLED=0 go build -mod=readonly -buildvcs=false ./cmd/server` all exited `0`.
  - Stage 2 Risk summary: `Risk: item 5 (new external Go dependency modernc.org/sqlite)`.
  - Running authored lines on `feat/tournament-engine-mvp` vs `main`: `5,844` insertions across `25` authored files (`5,864` across `26` files including `go.sum`). Stage 3 (`T6`) pending user go-ahead.

- **T6 Evidence (2026-11-26)**:
  - Scaffold & dependencies (`3ecbe7d`): Initialized React 19 + Vite 6 + TypeScript 5.8 + Vitest 3 project in `web/` with `package-lock.json` (`103` packages installed).
  - RED: `npm.cmd run test` failed to resolve `./router`, `./client`, and `./bracketView` from `web/src/router.test.ts`, `web/src/api/client.test.ts`, and `web/src/lib/bracketView.test.ts`.
  - GREEN: Implemented `web/src/types/api.ts`, `web/src/router.ts`, `web/src/api/client.ts`, `web/src/lib/bracketView.ts` (`3ecbe7d`), followed by UI views (`Header.tsx`, `StandingsTable.tsx`, `MatchCard.tsx`, `TournamentsPage.tsx`, `TournamentDetailPage.tsx`, `LeaderboardPage.tsx`, `PlayerProfilePage.tsx`, `App.tsx`, `main.tsx`, `styles.css`) and `README.md` (`5e99473`).
  - Verified: `npm.cmd run test` PASS (`3` test files, `13/13` tests passed), `npm.cmd run typecheck` (`tsc --noEmit`) PASS (exit `0`), `npm.cmd run build` (`vite build`, `39` modules transformed) PASS (exit `0`), plus Go backend regression `go test -count=1 -cover ./...` PASS (`domain` `94.3%`, `internal/app` `75.0%`, `internal/httpapi` `88.4%`, `internal/storage/sqlite` `73.5%`) and `go vet ./...` PASS (exit `0`). Risk: `item 5 (new external npm dependencies in web/)`.

- **Stage 3 Independent Verification (2026-11-26)**:
  - Verifier (`research`, read-only, diff `7448ffc..5e99473`): **S6 PASS**, **S1–S5 Go regression PASS**, `Blockers: none`.
  - Verified `0` Go backend files modified (`domain/`, `internal/`, `api/`, `cmd/`, `go.mod`, `go.sum`), zero `Co-Authored-By` trailers, clean English artifacts, and strict payload/path parity against `api/openapi.yaml`.
  - Verifier commands: `npm.cmd run typecheck` PASS (exit `0`), `vitest.cmd run --configLoader runner` PASS (`3` files, `13/13` tests), `vite.cmd build --configLoader runner` PASS (`39` modules, `721ms`), `go test -count=1 ./...` PASS, `go vet ./...` PASS. (Read-only sandbox restricted default Vite temp bundle writes under `web/node_modules/.vite-temp/`, so Vitest/Vite used `--configLoader runner`; standard `npm.cmd run test` and `npm.cmd run build` also passed directly in parent workspace.)
  - Stage 3 Risk summary: `Risk: item 5 (new external npm dependencies in web/)`.
  - Final MVP running lines on `feat/tournament-engine-mvp` vs `main` (`main..5e99473`): `9,009` insertions across `46` authored files (`11,356` insertions across `48` files including `go.sum` and `web/package-lock.json`). All 3 stages complete on `feat/tournament-engine-mvp`.

- **L4 (2026-11-26)** — Per-sport Elo separation request (on branch `feat/per-sport-elo`):
  > Podriamos sumar una por separacion de deporte por las dudas

- **T7 Evidence (2026-11-26)**:
  - RED: `go test -count=1 ./...` failed compilation after adding `TestPerSportEloIsolationAndSeeding`, `TestPerSportRatingsPersistenceAndRollback`, and `TestPerSportEndpoints`; `npm.cmd run test` failed `supports listSports and optional sport query filters on leaderboard and profile` (`api.listSports is not a function`).
  - GREEN (`438ee02`, `1299d38`): Added `player_sport_ratings` SQLite table + idempotent index, `NormalizeSport` & `effectiveSportElo` isolation in `internal/app`, `GET /api/v1/sports` + `?sport=` query support in `internal/httpapi` & `api/openapi.yaml`, and sport filter / profile breakdown in `web/` + `README.md`.
  - Verified: `go test -count=1 -cover ./...` PASS (`domain` `94.3%`, `internal/app` `78.1%`, `internal/httpapi` `87.4%`, `internal/storage/sqlite` `68.0%`), `go vet ./...` PASS (exit `0`), `go build ./cmd/server` PASS (exit `0`), `npm.cmd run test` PASS (`3` files, `14/14` tests), `npm.cmd run typecheck` PASS (exit `0`), and `npm.cmd run build` PASS (`39` modules, `707ms`). Risk: `item 3 (shared service, SQLite schema, and REST/OpenAPI contracts)`.

- **Per-Sport Elo Independent Verification (2026-11-26)**:
  - Verifier (`research`, read-only, diff `ae4bccc..1299d38`): **S7 PASS**, **S1–S6 regression PASS**, `Blockers: none`; confirmed `0` files changed under `domain/`, clean English artifacts, zero `Co-Authored-By` trailers, strict OpenAPI/Web contract parity, `go test -count=1 ./...` PASS, `go vet ./...` PASS, `npm.cmd run typecheck` PASS, `vitest.cmd run --configLoader runner` PASS (`14/14`), and `vite.cmd build --configLoader runner` PASS (`39` modules).
  - Risk summary: `Risk: item 3 (shared service, SQLite schema, and REST/OpenAPI contracts)`.

- **L5 (2026-11-26)** — Team Elo seeding & conditional member rating update request (on branch `feat/team-elo-seeding`):
  > Tambien si por ejemplo es un equipo en el cual ya existe un Elo individual, se tenga en cuenta para el posicionamiento del equipo
  > Si esta persona tiene ELO en ese deporte, lo deberia de modificar, caso contrario, no seria necesario. Tambien puede ser una opcion a la hora de crear el torneo

- **T8 Evidence (2026-11-26)**:
  - RED: `go test -count=1 ./...` failed compilation after adding `TestTeamSeedingByMemberEloAndConditionalMemberUpdate`, `TestTeamTournamentSQLitePersistenceAndLegacyMigration`, and `TestTeamEndpointsEndToEnd`; `npm.cmd run test` failed `supports createTeam, listTeams with sport query, and team tournaments` (`api.createTeam is not a function`).
  - GREEN (`81a87d9`, `e0b4178`): Added `teams`, `team_members`, `team_sport_ratings`, `tournament_teams` tables and idempotent `ensureTournamentColumns` migration (`participant_type`, `update_member_elo` on `tournaments`) in SQLite; added team creation, member sport-Elo seeding (`hydrateTeamElo`), and selective member Elo propagation (`propagateTeamDeltaToRatedMembers`) in `internal/app`; added `/api/v1/teams` + `/api/v1/teams/{id}` and team tournament DTOs in `internal/httpapi` & `api/openapi.yaml`; added team creation, team tournament mode, and team match/standings rendering in `web/` + `README.md`.
  - Verifier blocker & fix (`3a62d66`): Independent verifier caught that `propagateTeamDeltaToRatedMembers` used `hydrateTeamElo`-overwritten `member.Elo` (`sportElo`) instead of `players.elo` when computing global Elo delta. Added diverging Chess+Padel regression check in `TestTeamSeedingByMemberEloAndConditionalMemberUpdate`, observed RED (`1231 != 1247`), and fixed via `repo.GetPlayerByID` before `UpdatePlayerElo`.
  - Verified: `go test -count=1 ./...` PASS (`domain` `0.283s`, `internal/app` `0.998s`, `internal/httpapi` `2.444s`, `internal/storage/sqlite` `2.611s`), `go vet ./...` PASS (exit `0`), `go build ./cmd/server` PASS (exit `0`), `npm.cmd run test` PASS (`3` files, `15/15` tests), `npm.cmd run typecheck` PASS (exit `0`), `npm.cmd run build` PASS (`39` modules, `707ms`). (`-cover` on `httpapi.test.exe` was blocked by host Windows Smart App Control policy, so `httpapi` was verified uninstrumented via `go test -count=1 ./...`.) Risk: `item 1 (idempotent ALTER TABLE migration on existing SQLite tournaments table) & item 3 (shared service, SQLite schema, and REST/OpenAPI contracts)`.

- **Team Elo Independent Verification (2026-11-26)**:
  - Verifier (`research`, read-only, diff `7dc508c..e0b4178` + recheck `e0b4178..3a62d66`): **S8 PASS**, **S1–S7 regression PASS**, `Blockers: none`; confirmed `0` files changed under `domain/`, clean English artifacts, zero `Co-Authored-By` trailers, verified global Elo delta fix (`3a62d66`), `go test -count=1 ./...` PASS, `go vet ./...` PASS, `npm.cmd run typecheck` PASS, `vitest.cmd run --configLoader runner` PASS (`15/15`), and `vite.cmd build --configLoader runner` PASS (`39` modules).
  - Risk summary: `Risk: item 1 & item 3 (idempotent SQLite tournaments migration and shared service/REST/OpenAPI contracts)`.
