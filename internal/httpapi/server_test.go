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

func TestPerSportEndpoints(t *testing.T) {
	h := setupTestServer(t)

	createPlayer := func(handle, name string) string {
		rec := doJSON(t, h, http.MethodPost, "/api/v1/players", map[string]any{
			"handle": handle,
			"name":   name,
		})
		if rec.Code != http.StatusCreated {
			t.Fatalf("createPlayer(%s) status = %d (%s), want 201", handle, rec.Code, rec.Body.String())
		}
		var out struct {
			ID string `json:"id"`
		}
		decodeBody(t, rec, &out)
		return out.ID
	}

	p1 := createPlayer("nacho", "Nacho")
	p2 := createPlayer("lucas", "Lucas")

	// Play a Football 5 match (Nacho wins).
	f5Rec := doJSON(t, h, http.MethodPost, "/api/v1/tournaments", map[string]any{
		"name":       "F5 Night",
		"sport":      "Football 5",
		"format":     "single_elimination",
		"player_ids": []string{p1, p2},
	})
	if f5Rec.Code != http.StatusCreated {
		t.Fatalf("create f5 status = %d, want 201", f5Rec.Code)
	}
	var f5Detail struct {
		Tournament struct {
			ID string `json:"id"`
		} `json:"tournament"`
		Matches []struct {
			ID      string `json:"id"`
			PlayerA string `json:"player_a"`
			PlayerB string `json:"player_b"`
		} `json:"matches"`
	}
	decodeBody(t, f5Rec, &f5Detail)
	f5URL := "/api/v1/tournaments/" + f5Detail.Tournament.ID + "/matches/" + f5Detail.Matches[0].ID + "/report"
	sA, sB := 3, 0
	if f5Detail.Matches[0].PlayerA != p1 {
		sA, sB = 0, 3
	}
	_ = doJSON(t, h, http.MethodPost, f5URL, map[string]any{"reporter_id": p1, "score_a": sA, "score_b": sB})
	_ = doJSON(t, h, http.MethodPost, f5URL, map[string]any{"reporter_id": p2, "score_a": sA, "score_b": sB})

	// Play a Padel match (Lucas wins).
	padRec := doJSON(t, h, http.MethodPost, "/api/v1/tournaments", map[string]any{
		"name":       "Padel Night",
		"sport":      "Padel",
		"format":     "single_elimination",
		"player_ids": []string{p1, p2},
	})
	if padRec.Code != http.StatusCreated {
		t.Fatalf("create padel status = %d, want 201", padRec.Code)
	}
	var padDetail struct {
		Tournament struct {
			ID string `json:"id"`
		} `json:"tournament"`
		Matches []struct {
			ID      string `json:"id"`
			PlayerA string `json:"player_a"`
		} `json:"matches"`
	}
	decodeBody(t, padRec, &padDetail)
	padURL := "/api/v1/tournaments/" + padDetail.Tournament.ID + "/matches/" + padDetail.Matches[0].ID + "/report"
	pA, pB := 0, 2
	if padDetail.Matches[0].PlayerA == p2 {
		pA, pB = 2, 0
	}
	_ = doJSON(t, h, http.MethodPost, padURL, map[string]any{"reporter_id": p1, "score_a": pA, "score_b": pB})
	_ = doJSON(t, h, http.MethodPost, padURL, map[string]any{"reporter_id": p2, "score_a": pA, "score_b": pB})

	// GET /api/v1/sports
	sportsRec := doJSON(t, h, http.MethodGet, "/api/v1/sports", nil)
	if sportsRec.Code != http.StatusOK {
		t.Fatalf("sports status = %d, want 200", sportsRec.Code)
	}
	var sportsBody struct {
		Sports []string `json:"sports"`
	}
	decodeBody(t, sportsRec, &sportsBody)
	if len(sportsBody.Sports) != 2 || sportsBody.Sports[0] != "football 5" || sportsBody.Sports[1] != "padel" {
		t.Fatalf("unexpected sports body: %+v", sportsBody)
	}

	// GET /api/v1/leaderboard?sport=padel
	lbRec := doJSON(t, h, http.MethodGet, "/api/v1/leaderboard?sport=padel", nil)
	if lbRec.Code != http.StatusOK {
		t.Fatalf("padel leaderboard status = %d, want 200", lbRec.Code)
	}
	var lbBody struct {
		Entries []struct {
			Rank   int `json:"rank"`
			Player struct {
				Handle string `json:"handle"`
				Elo    int    `json:"elo"`
			} `json:"player"`
		} `json:"entries"`
	}
	decodeBody(t, lbRec, &lbBody)
	if len(lbBody.Entries) != 2 || lbBody.Entries[0].Player.Handle != "lucas" {
		t.Fatalf("expected lucas #1 in padel leaderboard, got %+v", lbBody)
	}

	// GET /api/v1/profiles/nacho?sport=padel
	profRec := doJSON(t, h, http.MethodGet, "/api/v1/profiles/nacho?sport=padel", nil)
	if profRec.Code != http.StatusOK {
		t.Fatalf("profile sport status = %d (%s), want 200", profRec.Code, profRec.Body.String())
	}
	var profBody struct {
		Rank         int `json:"rank"`
		SportRatings []struct {
			Sport string `json:"sport"`
			Elo   int    `json:"elo"`
		} `json:"sport_ratings"`
		RatingHistory []struct {
			Sport string `json:"sport"`
		} `json:"rating_history"`
	}
	decodeBody(t, profRec, &profBody)
	if profBody.Rank != 2 || len(profBody.SportRatings) != 2 || len(profBody.RatingHistory) != 1 || profBody.RatingHistory[0].Sport != "Padel" {
		t.Fatalf("unexpected sport profile response: %+v", profBody)
	}
}

func TestTeamEndpointsEndToEnd(t *testing.T) {
	h := setupTestServer(t)

	createPlayer := func(handle, name string, elo int) string {
		rec := doJSON(t, h, http.MethodPost, "/api/v1/players", map[string]any{
			"handle":      handle,
			"name":        name,
			"initial_elo": elo,
		})
		if rec.Code != http.StatusCreated {
			t.Fatalf("createPlayer(%s) status = %d, want 201", handle, rec.Code)
		}
		var out struct {
			ID string `json:"id"`
		}
		decodeBody(t, rec, &out)
		return out.ID
	}

	p1 := createPlayer("t_p1", "P1", 1400)
	p2 := createPlayer("t_p2", "P2", 1200)
	p3 := createPlayer("t_p3", "P3", 1100)
	p4 := createPlayer("t_p4", "P4", 1200)

	createTeam := func(name string, members []string) string {
		rec := doJSON(t, h, http.MethodPost, "/api/v1/teams", map[string]any{
			"name":       name,
			"member_ids": members,
		})
		if rec.Code != http.StatusCreated {
			t.Fatalf("createTeam(%s) status = %d (%s), want 201", name, rec.Code, rec.Body.String())
		}
		var out struct {
			ID string `json:"id"`
		}
		decodeBody(t, rec, &out)
		return out.ID
	}

	team1 := createTeam("Strikers", []string{p1, p2})
	team2 := createTeam("Defenders", []string{p3, p4})

	listRec := doJSON(t, h, http.MethodGet, "/api/v1/teams?sport=padel", nil)
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/teams status = %d, want 200", listRec.Code)
	}
	var listBody struct {
		Teams []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			Elo  int    `json:"elo"`
		} `json:"teams"`
	}
	decodeBody(t, listRec, &listBody)
	if len(listBody.Teams) != 2 || listBody.Teams[0].ID != team1 || listBody.Teams[0].Elo != 1300 {
		t.Fatalf("expected Strikers #1 with avg Elo 1300, got %+v", listBody.Teams)
	}

	trnRec := doJSON(t, h, http.MethodPost, "/api/v1/tournaments", map[string]any{
		"name":              "Team League",
		"sport":             "padel",
		"format":            "league",
		"team_ids":          []string{team2, team1},
		"seed_by_elo":       true,
		"update_member_elo": true,
	})
	if trnRec.Code != http.StatusCreated {
		t.Fatalf("create team tournament status = %d (%s), want 201", trnRec.Code, trnRec.Body.String())
	}
	var trnDetail struct {
		Tournament struct {
			ID              string `json:"id"`
			ParticipantType string `json:"participant_type"`
			UpdateMemberElo bool   `json:"update_member_elo"`
		} `json:"tournament"`
		Teams []struct {
			ID string `json:"id"`
		} `json:"teams"`
		Matches []struct {
			ID string `json:"id"`
		} `json:"matches"`
	}
	decodeBody(t, trnRec, &trnDetail)
	if trnDetail.Tournament.ParticipantType != "team" || !trnDetail.Tournament.UpdateMemberElo || len(trnDetail.Teams) != 2 || trnDetail.Teams[0].ID != team1 {
		t.Fatalf("unexpected team tournament detail: %+v", trnDetail)
	}

	reportURL := "/api/v1/tournaments/" + trnDetail.Tournament.ID + "/matches/" + trnDetail.Matches[0].ID + "/report"
	_ = doJSON(t, h, http.MethodPost, reportURL, map[string]any{"reporter_id": team1, "score_a": 2, "score_b": 0})
	confirmRec := doJSON(t, h, http.MethodPost, reportURL, map[string]any{"reporter_id": team2, "score_a": 2, "score_b": 0})
	if confirmRec.Code != http.StatusOK {
		t.Fatalf("confirm team match status = %d (%s), want 200", confirmRec.Code, confirmRec.Body.String())
	}

	getRec := doJSON(t, h, http.MethodGet, "/api/v1/tournaments/"+trnDetail.Tournament.ID, nil)
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET tournament detail status = %d, want 200", getRec.Code)
	}
	var loaded struct {
		Standings []struct {
			PlayerID string `json:"player_id"`
			Points   int    `json:"points"`
		} `json:"standings"`
	}
	decodeBody(t, getRec, &loaded)
	if len(loaded.Standings) != 2 || loaded.Standings[0].PlayerID != team1 || loaded.Standings[0].Points != 3 {
		t.Fatalf("unexpected team standings: %+v", loaded.Standings)
	}
}
