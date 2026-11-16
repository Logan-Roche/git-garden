package api

import (
	"slices"
	"testing"
)

func TestTimeline(t *testing.T) {
	e := newEnv(t)

	var empty Timeline
	e.do("GET", "/api/timeline", nil, &empty)
	if empty.First != "2026-10-05" || empty.Last != "2026-10-05" || !slices.Equal(empty.Seasons, []int{2026}) {
		t.Fatalf("empty garden: got %+v", empty)
	}

	bed := e.newBed(map[string]any{})
	e.plant(bed, "Tomato", 0, 0, "2024-05-01", "2024-10-01")
	e.plant(bed, "Garlic", 0, 1, "2026-10-01", "2027-07-01")

	var got Timeline
	e.do("GET", "/api/timeline", nil, &got)
	if got.First != "2024-05-01" || got.Last != "2027-07-01" {
		t.Errorf("range: got %s to %s, want 2024-05-01 to 2027-07-01", got.First, got.Last)
	}
	if want := []int{2024, 2025, 2026, 2027}; !slices.Equal(got.Seasons, want) {
		t.Errorf("seasons: got %v, want %v", got.Seasons, want)
	}
}
