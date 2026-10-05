package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestNewBedDefaultsToEightByFour(t *testing.T) {
	e := newEnv(t)
	bed := e.newBed(map[string]any{})
	if bed.Cols != 8 || bed.Rows != 4 || bed.Name != "Bed 1" {
		t.Fatalf("got %+v", bed)
	}
}

func TestGardenListsBeds(t *testing.T) {
	e := newEnv(t)
	e.newBed(map[string]any{"name": "Tomatoes"})

	var g struct {
		Beds []Bed `json:"beds"`
	}
	e.do("GET", "/api/garden", nil, &g)
	if len(g.Beds) != 1 || g.Beds[0].Name != "Tomatoes" {
		t.Fatalf("got %+v", g.Beds)
	}
}

func TestEmptyGardenSendsEmptyList(t *testing.T) {
	e := newEnv(t)
	var g map[string]json.RawMessage
	e.do("GET", "/api/garden", nil, &g)
	if string(g["beds"]) != "[]" {
		t.Fatalf(`beds = %s, want []`, g["beds"])
	}
}

func TestMoveAndRename(t *testing.T) {
	e := newEnv(t)
	bed := e.newBed(map[string]any{})

	var updated Bed
	code, raw := e.do("PATCH", fmt.Sprintf("/api/beds/%d", bed.ID),
		map[string]any{"x_in": 60, "name": "Back fence"}, &updated)
	if code != http.StatusOK || updated.XIn != 60 || updated.Name != "Back fence" {
		t.Fatalf("%d %s", code, raw)
	}
}

func TestPartialFeetAreRefused(t *testing.T) {
	e := newEnv(t)
	if code, _ := e.do("POST", "/api/beds", map[string]any{"width_in": 50}, nil); code != http.StatusBadRequest {
		t.Fatalf("status %d, want 400", code)
	}
}

func TestNonNumbersAreRefused(t *testing.T) {
	e := newEnv(t)
	if code, _ := e.do("POST", "/api/beds", map[string]any{"x_in": "12"}, nil); code != http.StatusBadRequest {
		t.Fatalf("status %d, want 400", code)
	}
}

func TestBedMustFitInGarden(t *testing.T) {
	e := newEnv(t)
	if code, _ := e.do("POST", "/api/beds", map[string]any{"x_in": 340}, nil); code != http.StatusBadRequest {
		t.Fatalf("status %d, want 400", code)
	}
}

func TestShrinkPastGrowingPlantIsRefused(t *testing.T) {
	e := newEnv(t)
	bed := e.newBed(map[string]any{})
	if _, err := e.srv.db.Exec(
		`INSERT INTO plantings (bed_id, cell_row, cell_col, plant_id, planted_on) VALUES (?, 0, 7, ?, '2026-05-01')`,
		bed.ID, e.plants["Kale"],
	); err != nil {
		t.Fatal(err)
	}

	code, raw := e.do("PATCH", fmt.Sprintf("/api/beds/%d", bed.ID), map[string]any{"width_in": 72}, nil)
	if code != http.StatusConflict || !strings.Contains(raw, "Kale") || !strings.Contains(raw, "A8") {
		t.Fatalf("%d %s", code, raw)
	}
}

func TestUnknownBedIs404(t *testing.T) {
	e := newEnv(t)
	if code, _ := e.do("PATCH", "/api/beds/99", map[string]any{}, nil); code != http.StatusNotFound {
		t.Fatalf("status %d, want 404", code)
	}
}
