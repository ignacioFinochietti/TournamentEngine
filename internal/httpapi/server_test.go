package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"tournament-engine/internal/app"
	"tournament-engine/internal/httpapi"
	"tournament-engine/internal/storage/sqlite"
)

func setupTestServer(t *testing.T) http.Handler {
	t.Helper()
	store, err := sqlite.Open(filepath.Join(t.TempDir(), "api_test.db"))
	if err != nil {
		t.Fatalf("sqlite.Open failed: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return httpapi.NewHandler(app.NewService(store))
}

func doJSON(t *testing.T, h http.Handler, method, target string, payload any) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	if payload != nil {
		if raw, ok := payload.(string); ok {
			body.WriteString(raw)
		} else if err := json.NewEncoder(&body).Encode(payload); err != nil {
			t.Fatalf("encode request failed: %v", err)
		}
	}
	req := httptest.NewRequest(method, target, &body)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder, dst any) {
	t.Helper()
	if err := json.Unmarshal(rec.Body.Bytes(), dst); err != nil {
		t.Fatalf("decode response (%s) failed: %v", rec.Body.String(), err)
	}
}

func TestHealthOpenAPIAndCORS(t *testing.T) {
	h := setupTestServer(t)

	rec := doJSON(t, h, http.MethodGet, "/healthz", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("/healthz status = %d, want 200", rec.Code)
	}
	var health map[string]string
	decodeBody(t, rec, &health)
	if health["status"] != "ok" {
		t.Fatalf("health = %+v, want status=ok", health)
	}

	specRec := doJSON(t, h, http.MethodGet, "/api/v1/openapi.yaml", nil)
	if specRec.Code != http.StatusOK {
		t.Fatalf("/api/v1/openapi.yaml status = %d, want 200", specRec.Code)
	}
	if ct := specRec.Header().Get("Content-Type"); !strings.Contains(ct, "application/yaml") {
		t.Errorf("openapi Content-Type = %q, want application/yaml", ct)
	}
	if !strings.Contains(specRec.Body.String(), "openapi: 3.1.0") {
		t.Errorf("openapi body missing openapi: 3.1.0 header")
	}

	corsRec := doJSON(t, h, http.MethodOptions, "/api/v1/players", nil)
	if corsRec.Code != http.StatusNoContent {
		t.Fatalf("OPTIONS status = %d, want 204", corsRec.Code)
	}
	if corsRec.Header().Get("Access-Control-Allow-Origin") == "" {
		t.Errorf("missing CORS Access-Control-Allow-Origin header")
	}
}

func TestPlayersTournamentsMatchesAndProfilesEndToEnd(t *testing.T) {
	h := setupTestServer(t)

	// Malformed JSON and unknown fields -> 400.
	if rec := doJSON(t, h, http.MethodPost, "/api/v1/players", "{broken"); rec.Code != http.StatusBadRequest {
		t.Fatalf("malformed JSON status = %d, want 400", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodPost, "/api/v1/players", `{"handle":"ok_1","name":"Ok","extra":1}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown field status = %d, want 400", rec.Code)
	}

	// Register 4 players.
	handles := []string{"leo", "mateo", "sofia", "valen"}
	playerIDs := make([]string, len(handles))
	for i, handle := range handles {
		rec := doJSON(t, h, http.MethodPost, "/api/v1/players", map[string]any{
			"handle":      handle,
			"name":        strings.ToUpper(handle),
			"initial_elo": 1200 + i*10,
		})
		if rec.Code != http.StatusCreated {
			t.Fatalf("create player %s status = %d (%s), want 201", handle, rec.Code, rec.Body.String())
		}
		var p struct {
			ID     string `json:"id"`
			Handle string `json:"handle"`
		}
		decodeBody(t, rec, &p)
		playerIDs[i] = p.ID
	}

	// Duplicate handle -> 409; invalid handle -> 400; unknown player -> 404.
	if rec := doJSON(t, h, http.MethodPost, "/api/v1/players", map[string]any{"handle": "leo", "name": "Dup"}); rec.Code != http.StatusConflict {
		t.Errorf("duplicate handle status = %d, want 409", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodPost, "/api/v1/players", map[string]any{"handle": "!", "name": "Bad"}); rec.Code != http.StatusBadRequest {
		t.Errorf("invalid handle status = %d, want 400", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodGet, "/api/v1/players/unknown", nil); rec.Code != http.StatusNotFound {
		t.Errorf("unknown player status = %d, want 404", rec.Code)
	}

	// List & get player -> 200.
	if rec := doJSON(t, h, http.MethodGet, "/api/v1/players", nil); rec.Code != http.StatusOK {
		t.Errorf("list players status = %d, want 200", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodGet, "/api/v1/players/"+playerIDs[0], nil); rec.Code != http.StatusOK {
		t.Errorf("get player status = %d, want 200", rec.Code)
	}

	// Invalid format / unknown player on tournament creation.
	if rec := doJSON(t, h, http.MethodPost, "/api/v1/tournaments", map[string]any{
		"name":       "Bad",
		"sport":      "padel",
		"format":     "swiss",
		"player_ids": playerIDs[:2],
	}); rec.Code != http.StatusBadRequest {
		t.Errorf("invalid format status = %d, want 400", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodPost, "/api/v1/tournaments", map[string]any{
		"name":       "Missing",
		"sport":      "padel",
		"format":     "league",
		"player_ids": []string{playerIDs[0], "missing"},
	}); rec.Code != http.StatusNotFound {
		t.Errorf("unknown tournament player status = %d, want 404", rec.Code)
	}

	// Create 3-player single elimination tournament (1 bye).
	tourRec := doJSON(t, h, http.MethodPost, "/api/v1/tournaments", map[string]any{
		"name":        "Copa F5",
		"sport":       "football5",
		"format":      "single_elimination",
		"player_ids":  playerIDs[:3],
		"seed_by_elo": true,
	})
	if tourRec.Code != http.StatusCreated {
		t.Fatalf("create single_elimination status = %d (%s), want 201", tourRec.Code, tourRec.Body.String())
	}
	var detail struct {
		Tournament struct {
			ID string `json:"id"`
		} `json:"tournament"`
		Matches []struct {
			ID      string `json:"id"`
			Round   int    `json:"round"`
			PlayerA string `json:"player_a"`
			PlayerB string `json:"player_b"`
			IsBye   bool   `json:"is_bye"`
		} `json:"matches"`
	}
	decodeBody(t, tourRec, &detail)
	if len(detail.Matches) != 3 {
		t.Fatalf("len(matches) = %d, want 3", len(detail.Matches))
	}

	// Create league and groups tournaments as well to verify standings & group_standings serialization.
	lgRec := doJSON(t, h, http.MethodPost, "/api/v1/tournaments", map[string]any{
		"name":       "Liga",
		"sport":      "padel",
		"format":     "league",
		"player_ids": playerIDs[:3],
	})
	if lgRec.Code != http.StatusCreated {
		t.Fatalf("create league status = %d (%s), want 201", lgRec.Code, lgRec.Body.String())
	}
	grpRec := doJSON(t, h, http.MethodPost, "/api/v1/tournaments", map[string]any{
		"name":       "Grupos",
		"sport":      "gaming",
		"format":     "groups",
		"player_ids": playerIDs,
		"num_groups": 2,
	})
	if grpRec.Code != http.StatusCreated {
		t.Fatalf("create groups status = %d (%s), want 201", grpRec.Code, grpRec.Body.String())
	}

	if rec := doJSON(t, h, http.MethodGet, "/api/v1/tournaments", nil); rec.Code != http.StatusOK {
		t.Errorf("list tournaments status = %d, want 200", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodGet, "/api/v1/tournaments/"+detail.Tournament.ID, nil); rec.Code != http.StatusOK {
		t.Errorf("get tournament detail status = %d, want 200", rec.Code)
	}

	// Find playable semi-final and final in Copa F5.
	var semiID, pA, pB, finalID string
	for _, m := range detail.Matches {
		if m.Round == 1 && !m.IsBye {
			semiID, pA, pB = m.ID, m.PlayerA, m.PlayerB
		}
		if m.Round == 2 {
			finalID = m.ID
		}
	}

	reportURL := "/api/v1/tournaments/" + detail.Tournament.ID + "/matches/" + semiID + "/report"
	resolveURL := "/api/v1/tournaments/" + detail.Tournament.ID + "/matches/" + semiID + "/resolve"

	// Non-participant -> 403.
	if rec := doJSON(t, h, http.MethodPost, reportURL, map[string]any{
		"reporter_id": playerIDs[3],
		"score_a":     2,
		"score_b":     1,
	}); rec.Code != http.StatusForbidden {
		t.Errorf("non-participant status = %d, want 403", rec.Code)
	}

	// First report -> 200 reported.
	r1 := doJSON(t, h, http.MethodPost, reportURL, map[string]any{
		"reporter_id": pA,
		"score_a":     3,
		"score_b":     1,
	})
	if r1.Code != http.StatusOK {
		t.Fatalf("first report status = %d (%s), want 200", r1.Code, r1.Body.String())
	}

	// Self-confirmation attempt -> 409.
	if rec := doJSON(t, h, http.MethodPost, reportURL, map[string]any{
		"reporter_id": pA,
		"score_a":     3,
		"score_b":     1,
	}); rec.Code != http.StatusConflict {
		t.Errorf("self-confirm status = %d, want 409", rec.Code)
	}

	// Conflicting report -> 200 disputed.
	rDisp := doJSON(t, h, http.MethodPost, reportURL, map[string]any{
		"reporter_id": pB,
		"score_a":     1,
		"score_b":     3,
	})
	if rDisp.Code != http.StatusOK {
		t.Fatalf("conflicting report status = %d, want 200", rDisp.Code)
	}
	var dispOut struct {
		Match struct {
			Status string `json:"status"`
		} `json:"match"`
	}
	decodeBody(t, rDisp, &dispOut)
	if dispOut.Match.Status != "disputed" {
		t.Fatalf("status = %q, want disputed", dispOut.Match.Status)
	}

	// Resolve dispute -> 200 confirmed + advanced_match + 2 rating_changes.
	resRec := doJSON(t, h, http.MethodPost, resolveURL, map[string]any{
		"score_a": 3,
		"score_b": 1,
	})
	if resRec.Code != http.StatusOK {
		t.Fatalf("resolve status = %d (%s), want 200", resRec.Code, resRec.Body.String())
	}
	var resOut struct {
		Match struct {
			Status string `json:"status"`
		} `json:"match"`
		AdvancedMatch *struct {
			ID string `json:"id"`
		} `json:"advanced_match"`
		RatingChanges []map[string]any `json:"rating_changes"`
	}
	decodeBody(t, resRec, &resOut)
	if resOut.Match.Status != "confirmed" || resOut.AdvancedMatch == nil || resOut.AdvancedMatch.ID != finalID || len(resOut.RatingChanges) != 2 {
		t.Fatalf("unexpected resolve output: %+v", resOut)
	}

	// Confirm final via matching opponent scores -> 200 confirmed, advanced_match nil, tournament completed.
	finalReportURL := "/api/v1/tournaments/" + detail.Tournament.ID + "/matches/" + finalID + "/report"
	_ = doJSON(t, h, http.MethodPost, finalReportURL, map[string]any{
		"reporter_id": playerIDs[2],
		"score_a":     2,
		"score_b":     1,
	})
	finalConfirm := doJSON(t, h, http.MethodPost, finalReportURL, map[string]any{
		"reporter_id": pA,
		"score_a":     2,
		"score_b":     1,
	})
	if finalConfirm.Code != http.StatusOK {
		t.Fatalf("final confirm status = %d (%s), want 200", finalConfirm.Code, finalConfirm.Body.String())
	}
	var finalOut struct {
		TournamentStatus string `json:"tournament_status"`
	}
	decodeBody(t, finalConfirm, &finalOut)
	if finalOut.TournamentStatus != "completed" {
		t.Errorf("tournament_status = %q, want completed", finalOut.TournamentStatus)
	}

	// Leaderboard and public profile.
	lbRec := doJSON(t, h, http.MethodGet, "/api/v1/leaderboard", nil)
	if lbRec.Code != http.StatusOK {
		t.Fatalf("leaderboard status = %d, want 200", lbRec.Code)
	}
	var lb struct {
		Entries []struct {
			Rank   int `json:"rank"`
			Player struct {
				Handle string `json:"handle"`
				Elo    int    `json:"elo"`
			} `json:"player"`
		} `json:"entries"`
	}
	decodeBody(t, lbRec, &lb)
	if len(lb.Entries) != 4 || lb.Entries[0].Rank != 1 {
		t.Fatalf("unexpected leaderboard: %+v", lb)
	}

	profRec := doJSON(t, h, http.MethodGet, "/api/v1/profiles/sofia", nil)
	if profRec.Code != http.StatusOK {
		t.Fatalf("profile status = %d (%s), want 200", profRec.Code, profRec.Body.String())
	}
	var prof struct {
		RatingHistory []map[string]any `json:"rating_history"`
	}
	decodeBody(t, profRec, &prof)
	if len(prof.RatingHistory) != 1 {
		t.Errorf("expected 1 rating history entry for sofia, got %d", len(prof.RatingHistory))
	}

	if rec := doJSON(t, h, http.MethodGet, "/api/v1/profiles/ghost", nil); rec.Code != http.StatusNotFound {
		t.Errorf("unknown profile status = %d, want 404", rec.Code)
	}
}
