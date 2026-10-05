package api

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func (e *testEnv) mustPlant(bed Bed, name string, row, col int, plantedOn, removedOn string) {
	e.t.Helper()
	if code, raw, _ := e.plant(bed, name, row, col, plantedOn, removedOn); code != http.StatusCreated {
		e.t.Fatalf("plant %s: %d %s", name, code, raw)
	}
}

func (e *testEnv) check(bed Bed, name, on string) RotationCheck {
	e.t.Helper()
	var c RotationCheck
	e.do("GET", fmt.Sprintf("/api/beds/%d/rotation-check?plant_id=%d&on=%s", bed.ID, e.plants[name], on), nil, &c)
	return c
}

func TestSameFamilyLastYearWarns(t *testing.T) {
	e := newEnv(t)
	bed := e.newBed(map[string]any{})
	e.mustPlant(bed, "Tomato", 0, 0, "2025-05-01", "2025-10-01")

	c := e.check(bed, "Pepper", "2026-05-01")
	if c.OK || !strings.Contains(c.Message, "Tomato from the nightshade family grew in this bed in 2025") {
		t.Fatalf("got %+v", c)
	}
}

func TestThreeYearsLaterIsClear(t *testing.T) {
	e := newEnv(t)
	bed := e.newBed(map[string]any{})
	e.mustPlant(bed, "Tomato", 0, 0, "2023-05-01", "2023-10-01")

	if !e.check(bed, "Tomato", "2026-05-01").OK {
		t.Error("2026 should be clear after 2023")
	}
	if e.check(bed, "Tomato", "2025-05-01").OK {
		t.Error("2025 should be flagged after 2023")
	}
}

func TestDifferentFamilyIsClear(t *testing.T) {
	e := newEnv(t)
	bed := e.newBed(map[string]any{})
	e.mustPlant(bed, "Tomato", 0, 0, "2025-05-01", "2025-10-01")
	if !e.check(bed, "Bush bean", "2026-05-01").OK {
		t.Fatal("beans after tomatoes should be clear")
	}
}

func TestOtherBedsDontCount(t *testing.T) {
	e := newEnv(t)
	bed := e.newBed(map[string]any{})
	other := e.newBed(map[string]any{"y_in": 96})
	e.mustPlant(other, "Tomato", 0, 0, "2025-05-01", "2025-10-01")
	if !e.check(bed, "Tomato", "2026-05-01").OK {
		t.Fatal("a tomato in another bed shouldn't count")
	}
}

func TestSameSeasonDoesntCount(t *testing.T) {
	e := newEnv(t)
	bed := e.newBed(map[string]any{})
	e.mustPlant(bed, "Tomato", 0, 0, "2026-05-01", "2026-10-01")
	if !e.check(bed, "Tomato", "2026-06-01").OK {
		t.Fatal("a second tomato in the same season should be clear")
	}
}

func TestMessageListsEveryConflict(t *testing.T) {
	e := newEnv(t)
	bed := e.newBed(map[string]any{})
	e.mustPlant(bed, "Tomato", 0, 0, "2024-05-01", "2024-10-01")
	e.mustPlant(bed, "Eggplant", 1, 0, "2025-05-01", "2025-10-01")

	c := e.check(bed, "Pepper", "2026-05-01")
	if len(c.Conflicts) != 2 ||
		!strings.Contains(c.Message, "Eggplant and Tomato") ||
		!strings.Contains(c.Message, "2024 and 2025") {
		t.Fatalf("got %+v", c)
	}
}

func TestUnknownPlantIsRefused(t *testing.T) {
	e := newEnv(t)
	bed := e.newBed(map[string]any{})
	code, _ := e.do("GET", fmt.Sprintf("/api/beds/%d/rotation-check?plant_id=9999", bed.ID), nil, nil)
	if code != http.StatusBadRequest {
		t.Fatalf("status %d, want 400", code)
	}
}

func TestJoinList(t *testing.T) {
	cases := map[string][]string{
		"":              nil,
		"a":             {"a"},
		"a and b":       {"a", "b"},
		"a, b and c":    {"a", "b", "c"},
	}
	for want, in := range cases {
		if got := joinList(in); got != want {
			t.Errorf("joinList(%v) = %q, want %q", in, got, want)
		}
	}
}
