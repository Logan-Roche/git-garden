package api

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
)

type squareHistoryResponse struct {
	Square    string     `json:"square"`
	Plantings []Planting `json:"plantings"`
}

func (e *testEnv) namesOn(on string) []string {
	e.t.Helper()
	var found []Planting
	e.do("GET", "/api/plantings?on="+on, nil, &found)
	names := []string{}
	for _, p := range found {
		names = append(names, p.PlantName)
	}
	return names
}

func (e *testEnv) history(bed Bed, row, col int) squareHistoryResponse {
	e.t.Helper()
	var h squareHistoryResponse
	e.do("GET", fmt.Sprintf("/api/beds/%d/squares/%d/%d/history", bed.ID, row, col), nil, &h)
	return h
}

func TestPointInTimeView(t *testing.T) {
	e := newEnv(t)
	bed := e.newBed(map[string]any{})
	e.plant(bed, "Tomato", 0, 0, "2025-05-01", "2025-10-01")
	e.plant(bed, "Garlic", 0, 0, "2025-10-15", "")

	cases := map[string][]string{
		"2025-04-30": {},
		"2025-07-04": {"Tomato"},
		"2025-10-01": {}, // pulled that day
		"2026-03-01": {"Garlic"},
	}
	for on, want := range cases {
		if got := e.namesOn(on); !slices.Equal(got, want) {
			t.Errorf("on %s: got %v, want %v", on, got, want)
		}
	}
}

func TestPullingKeepsHistory(t *testing.T) {
	e := newEnv(t)
	bed := e.newBed(map[string]any{})
	_, _, p := e.plant(bed, "Kale", 1, 2, "2026-03-01", "")

	code, raw := e.do("POST", fmt.Sprintf("/api/plantings/%d/remove", p.ID),
		map[string]any{"removed_on": "2026-06-01"}, nil)
	if code != http.StatusOK {
		t.Fatalf("%d %s", code, raw)
	}

	h := e.history(bed, 1, 2)
	if h.Square != "B3" || len(h.Plantings) != 1 || h.Plantings[0].PlantName != "Kale" {
		t.Fatalf("got %+v", h)
	}
	if got := h.Plantings[0].RemovedOn; got == nil || *got != "2026-06-01" {
		t.Fatalf("removed_on = %v, want 2026-06-01", got)
	}
}

func TestPullingDefaultsToToday(t *testing.T) {
	e := newEnv(t)
	bed := e.newBed(map[string]any{})
	_, _, p := e.plant(bed, "Kale", 0, 0, "2026-03-01", "")

	var pulled Planting
	e.do("POST", fmt.Sprintf("/api/plantings/%d/remove", p.ID), nil, &pulled)
	if pulled.RemovedOn == nil || *pulled.RemovedOn != "2026-10-05" {
		t.Fatalf("removed_on = %v, want 2026-10-05", pulled.RemovedOn)
	}
}

func TestHistoryIsNewestFirst(t *testing.T) {
	e := newEnv(t)
	bed := e.newBed(map[string]any{})
	e.plant(bed, "Tomato", 0, 0, "2024-05-01", "2024-10-01")
	e.plant(bed, "Bush bean", 0, 0, "2025-05-01", "2025-09-01")

	var names []string
	for _, p := range e.history(bed, 0, 0).Plantings {
		names = append(names, p.PlantName)
	}
	if !slices.Equal(names, []string{"Bush bean", "Tomato"}) {
		t.Fatalf("got %v", names)
	}
}

func TestOccupiedSquareIsRefused(t *testing.T) {
	e := newEnv(t)
	bed := e.newBed(map[string]any{})
	e.plant(bed, "Tomato", 0, 0, "2026-05-01", "")

	code, raw, _ := e.plant(bed, "Pepper", 0, 0, "2026-06-01", "")
	if code != http.StatusConflict || !strings.Contains(raw, "A1 already has Tomato") {
		t.Fatalf("%d %s", code, raw)
	}
}

func TestOpenEndedBackfillBeforeLaterPlantingIsRefused(t *testing.T) {
	e := newEnv(t)
	bed := e.newBed(map[string]any{})
	e.plant(bed, "Garlic", 0, 0, "2026-03-01", "")

	// No end date would overlap the garlic forever.
	if code, raw, _ := e.plant(bed, "Tomato", 0, 0, "2025-05-01", ""); code != http.StatusConflict {
		t.Fatalf("%d %s", code, raw)
	}
	// With an end date it fits.
	if code, raw, _ := e.plant(bed, "Tomato", 0, 0, "2025-05-01", "2025-10-01"); code != http.StatusCreated {
		t.Fatalf("%d %s", code, raw)
	}
}

func TestPullingTwiceIsRefused(t *testing.T) {
	e := newEnv(t)
	bed := e.newBed(map[string]any{})
	_, _, p := e.plant(bed, "Kale", 0, 0, "2026-03-01", "")
	path := fmt.Sprintf("/api/plantings/%d/remove", p.ID)

	e.do("POST", path, map[string]any{"removed_on": "2026-06-01"}, nil)
	if code, _ := e.do("POST", path, map[string]any{"removed_on": "2026-07-01"}, nil); code != http.StatusConflict {
		t.Fatalf("status %d, want 409", code)
	}
}

func TestPullingBeforePlantingIsRefused(t *testing.T) {
	e := newEnv(t)
	bed := e.newBed(map[string]any{})
	_, _, p := e.plant(bed, "Kale", 0, 0, "2026-03-01", "")

	code, _ := e.do("POST", fmt.Sprintf("/api/plantings/%d/remove", p.ID),
		map[string]any{"removed_on": "2026-01-01"}, nil)
	if code != http.StatusBadRequest {
		t.Fatalf("status %d, want 400", code)
	}
}

func TestSquareOutsideBedIsRefused(t *testing.T) {
	e := newEnv(t)
	bed := e.newBed(map[string]any{})
	if code, _, _ := e.plant(bed, "Kale", 4, 0, "2026-03-01", ""); code != http.StatusBadRequest {
		t.Fatalf("status %d, want 400", code)
	}
}

func TestBadDateIsRefused(t *testing.T) {
	e := newEnv(t)
	bed := e.newBed(map[string]any{})
	if code, _, _ := e.plant(bed, "Kale", 0, 0, "March", ""); code != http.StatusBadRequest {
		t.Fatalf("status %d, want 400", code)
	}
}
