package api

import (
	"fmt"
	"testing"
)

func TestSeedDemo(t *testing.T) {
	e := newEnv(t)
	if err := e.srv.SeedDemo(); err != nil {
		t.Fatal(err)
	}

	var g struct {
		Beds []Bed `json:"beds"`
	}
	e.do("GET", "/api/garden", nil, &g)
	if len(g.Beds) != 3 {
		t.Fatalf("got %d beds, want 3", len(g.Beds))
	}

	// The README's walkthrough: tomatoes warn in the side yard, not in the herb box.
	rotation := func(bed Bed) RotationCheck {
		var c RotationCheck
		e.do("GET", fmt.Sprintf("/api/beds/%d/rotation-check?plant_id=%d", bed.ID, e.plants["Tomato"]), nil, &c)
		return c
	}
	if rotation(g.Beds[1]).OK {
		t.Error("expected a rotation warning for tomatoes in the side yard")
	}
	if !rotation(g.Beds[2]).OK {
		t.Error("expected tomatoes in the herb box to be fine")
	}

	if got := e.plan(); len(got) != 8 {
		t.Errorf("expected 8 sketched squares for next season, got %v", got)
	}

	// The sketch follows the rotation: tomatoes are fine in the back fence next spring.
	var c RotationCheck
	e.do("GET", fmt.Sprintf("/api/beds/%d/rotation-check?plant_id=%d&on=2027-04-15",
		g.Beds[0].ID, e.plants["Tomato"]), nil, &c)
	if !c.OK {
		t.Errorf("expected tomatoes back in the back fence next spring to be fine: %s", c.Message)
	}

	if err := e.srv.SeedDemo(); err == nil {
		t.Error("expected seeding a garden that already has beds to fail")
	}
}
