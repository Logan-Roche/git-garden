package api

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
)

func (e *testEnv) sketch(bed Bed, name string, row, col int) (int, string) {
	e.t.Helper()
	return e.do("PUT", fmt.Sprintf("/api/beds/%d/plan/%d/%d", bed.ID, row, col),
		map[string]any{"plant_id": e.plants[name]}, nil)
}

func (e *testEnv) plan() []string {
	e.t.Helper()
	var items []PlanItem
	e.do("GET", "/api/plan", nil, &items)
	out := []string{}
	for _, it := range items {
		out = append(out, squareLabel(it.CellRow, it.CellCol)+" "+it.PlantName)
	}
	return out
}

func TestSketchingIsFreelyEditable(t *testing.T) {
	e := newEnv(t)
	bed := e.newBed(map[string]any{})

	if code, raw := e.sketch(bed, "Tomato", 0, 0); code != http.StatusOK {
		t.Fatalf("%d %s", code, raw)
	}
	e.sketch(bed, "Pea", 0, 1)
	e.sketch(bed, "Pepper", 0, 0) // changed our mind about A1

	if got, want := e.plan(), []string{"A1 Pepper", "A2 Pea"}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}

	e.do("DELETE", fmt.Sprintf("/api/beds/%d/plan/0/1", bed.ID), nil, nil)
	if got, want := e.plan(), []string{"A1 Pepper"}; !slices.Equal(got, want) {
		t.Fatalf("after clearing A2: got %v, want %v", got, want)
	}

	e.do("DELETE", "/api/plan", nil, nil)
	if got := e.plan(); len(got) != 0 {
		t.Fatalf("after clearing the plan: got %v", got)
	}

	if code, _ := e.sketch(bed, "Tomato", 4, 0); code != http.StatusBadRequest {
		t.Errorf("square outside the bed: got %d, want 400", code)
	}
	// Nothing sketched is history: the bed has no plantings at all.
	if got := e.history(bed, 0, 0); len(got.Plantings) != 0 {
		t.Errorf("sketching recorded plantings: %+v", got.Plantings)
	}
}

func TestPlantingThePlan(t *testing.T) {
	e := newEnv(t)
	bed := e.newBed(map[string]any{})
	e.plant(bed, "Kale", 0, 0, "2026-03-01", "")  // will make way for tomatoes
	e.plant(bed, "Basil", 0, 2, "2026-05-01", "") // planned again, so it stays

	e.sketch(bed, "Tomato", 0, 0)
	e.sketch(bed, "Pea", 0, 1)
	e.sketch(bed, "Basil", 0, 2)

	var result PlantedPlan
	code, raw := e.do("POST", "/api/plan/plant", map[string]any{"planted_on": "2027-04-15"}, &result)
	if code != http.StatusOK {
		t.Fatalf("%d %s", code, raw)
	}
	if result != (PlantedPlan{Planted: 2, Pulled: 1, Kept: 1}) {
		t.Errorf("got %+v, want 2 planted, 1 pulled, 1 kept", result)
	}

	if got, want := e.namesOn("2027-05-01"), []string{"Tomato", "Pea", "Basil"}; !slices.Equal(got, want) {
		t.Errorf("garden after planting: got %v, want %v", got, want)
	}
	h := e.history(bed, 0, 0)
	if len(h.Plantings) != 2 || h.Plantings[1].PlantName != "Kale" ||
		h.Plantings[1].RemovedOn == nil || *h.Plantings[1].RemovedOn != "2027-04-15" {
		t.Errorf("kale should have come out the day the tomatoes went in: %+v", h.Plantings)
	}
	if got := e.plan(); len(got) != 0 {
		t.Errorf("the plan should be empty once planted, got %v", got)
	}
}

func TestPlantingThePlanIsAllOrNothing(t *testing.T) {
	e := newEnv(t)
	bed := e.newBed(map[string]any{"name": "North"})
	e.plant(bed, "Kale", 0, 0, "2026-03-01", "")
	e.plant(bed, "Garlic", 0, 1, "2027-06-01", "") // already booked for later

	e.sketch(bed, "Tomato", 0, 0)
	e.sketch(bed, "Pea", 0, 1)

	code, raw := e.do("POST", "/api/plan/plant", map[string]any{"planted_on": "2027-04-15"}, nil)
	if code != http.StatusConflict || !strings.Contains(raw, "North") || !strings.Contains(raw, "Garlic") {
		t.Fatalf("got %d %s, want a 409 naming the bed and the garlic", code, raw)
	}
	// The kale pull and tomato planting from the first square were rolled back.
	if got, want := e.namesOn("2027-05-01"), []string{"Kale"}; !slices.Equal(got, want) {
		t.Errorf("garden after failed planting: got %v, want %v", got, want)
	}
	if got := e.plan(); len(got) != 2 {
		t.Errorf("the plan should be untouched, got %v", got)
	}
}

func TestPlantingAnEmptyPlanIsRefused(t *testing.T) {
	e := newEnv(t)
	if code, _ := e.do("POST", "/api/plan/plant", nil, nil); code != http.StatusBadRequest {
		t.Errorf("got %d, want 400", code)
	}
}

func TestShrinkingABedDropsSketchedSquares(t *testing.T) {
	e := newEnv(t)
	bed := e.newBed(map[string]any{}) // 8 x 4
	e.sketch(bed, "Pea", 0, 0)
	e.sketch(bed, "Pea", 0, 7)

	if code, raw := e.do("PATCH", fmt.Sprintf("/api/beds/%d", bed.ID),
		map[string]any{"width_in": 48}, nil); code != http.StatusOK {
		t.Fatalf("%d %s", code, raw)
	}
	if got, want := e.plan(), []string{"A1 Pea"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
