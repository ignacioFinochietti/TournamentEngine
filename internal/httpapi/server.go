// Package httpapi exposes the Tournament Engine REST API and embedded OpenAPI contract.
package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"tournament-engine/api"
	"tournament-engine/domain"
	"tournament-engine/internal/app"
)

var errBadJSON = errors.New("malformed JSON payload")

type server struct {
	svc *app.Service
}

// NewHandler constructs the HTTP router for all Tournament Engine endpoints.
func NewHandler(svc *app.Service) http.Handler {
	s := &server{svc: svc}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /api/v1/openapi.yaml", s.handleOpenAPI)

	mux.HandleFunc("POST /api/v1/players", s.handleCreatePlayer)
	mux.HandleFunc("GET /api/v1/players", s.handleListPlayers)
	mux.HandleFunc("GET /api/v1/players/{id}", s.handleGetPlayer)

	mux.HandleFunc("POST /api/v1/teams", s.handleCreateTeam)
	mux.HandleFunc("GET /api/v1/teams", s.handleListTeams)
	mux.HandleFunc("GET /api/v1/teams/{id}", s.handleGetTeam)

	mux.HandleFunc("GET /api/v1/profiles/{handle}", s.handleGetPublicProfile)
	mux.HandleFunc("GET /api/v1/leaderboard", s.handleGetLeaderboard)
	mux.HandleFunc("GET /api/v1/sports", s.handleListSports)

	mux.HandleFunc("POST /api/v1/tournaments", s.handleCreateTournament)
	mux.HandleFunc("GET /api/v1/tournaments", s.handleListTournaments)
	mux.HandleFunc("GET /api/v1/tournaments/{id}", s.handleGetTournamentDetail)

	mux.HandleFunc("POST /api/v1/tournaments/{id}/matches/{matchId}/report", s.handleReportMatch)
	mux.HandleFunc("POST /api/v1/tournaments/{id}/matches/{matchId}/resolve", s.handleResolveDispute)

	return withCORS(mux)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// shortcut: permissive CORS for local MVP dev; restrict allowed origins before production
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *server) handleOpenAPI(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(api.OpenAPISpec)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	const maxBodyBytes = 1 << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("%w: %s", errBadJSON, err.Error())
	}
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		return fmt.Errorf("%w: unexpected trailing data", errBadJSON)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

type apiErrorBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func writeError(w http.ResponseWriter, err error) {
	status, code, msg := mapErrorStatus(err)
	var body apiErrorBody
	body.Error.Code = code
	body.Error.Message = msg
	writeJSON(w, status, body)
}

func mapErrorStatus(err error) (status int, code, msg string) {
	switch {
	case errors.Is(err, app.ErrNotFound), errors.Is(err, domain.ErrMatchNotFound):
		return http.StatusNotFound, "not_found", err.Error()
	case errors.Is(err, domain.ErrNotParticipant):
		return http.StatusForbidden, "forbidden", err.Error()
	case errors.Is(err, app.ErrConflict),
		errors.Is(err, domain.ErrAlreadyReported),
		errors.Is(err, domain.ErrMatchAlreadyConfirmed),
		errors.Is(err, domain.ErrMatchDisputed),
		errors.Is(err, domain.ErrInvalidTransition),
		errors.Is(err, domain.ErrSlotConflict),
		errors.Is(err, domain.ErrByeMatch),
		errors.Is(err, domain.ErrMatchNotReady):
		return http.StatusConflict, "conflict", err.Error()
	case errors.Is(err, errBadJSON),
		errors.Is(err, app.ErrInvalidInput),
		errors.Is(err, domain.ErrInvalidPlayerID),
		errors.Is(err, domain.ErrSamePlayer),
		errors.Is(err, domain.ErrInvalidKFactor),
		errors.Is(err, domain.ErrInvalidOutcome),
		errors.Is(err, domain.ErrInvalidScore),
		errors.Is(err, domain.ErrDrawNotAllowed),
		errors.Is(err, domain.ErrInvalidTournamentID),
		errors.Is(err, domain.ErrInsufficientPlayers),
		errors.Is(err, domain.ErrDuplicatePlayer),
		errors.Is(err, domain.ErrInvalidGroupCount):
		return http.StatusBadRequest, "bad_request", err.Error()
	default:
		return http.StatusInternalServerError, "internal_error", "internal server error"
	}
}
