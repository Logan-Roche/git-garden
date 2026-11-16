package api

import (
	"net/http"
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

func TestCompareSeasons(t *testing.T) {
	e := newEnv(t)
	bed := e.newBed(map[string]any{"name": "North"})
	e.plant(bed, "Tomato", 0, 0, "2025-05-01", "2025-10-01")
	e.plant(bed, "Onion", 0, 0, "2026-04-01", "")
	e.plant(bed, "Basil", 0, 1, "2025-05-01", "")            // both seasons, same planting
	e.plant(bed, "Kale", 0, 2, "2026-04-01", "")             // only the second
	e.plant(bed, "Pepper", 0, 3, "2025-05-01", "2025-10-01") // only the first

	var c Comparison
	if code, raw := e.do("GET", "/api/compare?from=2025-07-01&to=2026-07-01", nil, &c); code != http.StatusOK {
		t.Fatalf("%d %s", code, raw)
	}
	if len(c.Before) != 3 || len(c.After) != 3 {
		t.Errorf("got %d before and %d after, want 3 and 3", len(c.Before), len(c.After))
	}

	got := []string{}
	for _, ch := range c.Changes {
		if ch.BedName != "North" {
			t.Errorf("%s: bed name %q, want North", ch.Square, ch.BedName)
		}
		got = append(got, ch.Square+" "+ch.Kind)
	}
	want := []string{"A1 changed", "A3 added", "A4 removed"}
	if !slices.Equal(got, want) {
		t.Errorf("changes: got %v, want %v", got, want)
	}

	if code, _ := e.do("GET", "/api/compare?from=2025-07-01", nil, nil); code != http.StatusBadRequest {
		t.Errorf("missing date: got %d, want 400", code)
	}
}
