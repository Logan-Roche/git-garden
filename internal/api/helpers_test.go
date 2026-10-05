package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/Logan-Roche/git-garden/internal/db"
)

// testEnv is a server on a fresh database, with "today" fixed to Oct 5, 2026.
type testEnv struct {
	t      *testing.T
	srv    *Server
	mux    *http.ServeMux
	plants map[string]int // plant name -> id
}

func newEnv(t *testing.T) *testEnv {
	t.Helper()
	conn, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })

	srv := New(conn)
	srv.now = func() time.Time { return time.Date(2026, time.October, 5, 12, 0, 0, 0, time.UTC) }
	mux := http.NewServeMux()
	srv.Routes(mux)

	e := &testEnv{t: t, srv: srv, mux: mux, plants: map[string]int{}}
	var plants []Plant
	e.do("GET", "/api/plants", nil, &plants)
	for _, p := range plants {
		e.plants[p.Name] = p.ID
	}
	return e
}

// do sends a request, decodes the JSON response into out when out isn't nil,
// and returns the status code and the raw response body.
func (e *testEnv) do(method, path string, payload, out any) (int, string) {
	e.t.Helper()
	var buf bytes.Buffer
	if payload != nil {
		if err := json.NewEncoder(&buf).Encode(payload); err != nil {
			e.t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.mux.ServeHTTP(rec, req)

	if out != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
			e.t.Fatalf("%s %s: can't decode %q: %v", method, path, rec.Body.String(), err)
		}
	}
	return rec.Code, rec.Body.String()
}

func (e *testEnv) newBed(payload map[string]any) Bed {
	e.t.Helper()
	var bed Bed
	if code, raw := e.do("POST", "/api/beds", payload, &bed); code != http.StatusCreated {
		e.t.Fatalf("create bed: %d %s", code, raw)
	}
	return bed
}

// plant adds a planting through the API. removedOn may be "".
func (e *testEnv) plant(bed Bed, name string, row, col int, plantedOn, removedOn string) (int, string, Planting) {
	e.t.Helper()
	id, ok := e.plants[name]
	if !ok {
		e.t.Fatalf("no plant named %q", name)
	}
	payload := map[string]any{"plant_id": id, "cell_row": row, "cell_col": col, "planted_on": plantedOn}
	if removedOn != "" {
		payload["removed_on"] = removedOn
	}
	var p Planting
	code, raw := e.do("POST", fmt.Sprintf("/api/beds/%d/plantings", bed.ID), payload, &p)
	return code, raw, p
}
