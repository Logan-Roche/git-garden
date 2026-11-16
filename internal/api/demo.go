package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"
)

type demoPlanting struct {
	bed       int // index into the demo beds
	plant     string
	squares   []string
	plantedOn string
	removedOn string // "" means still growing
}

// SeedDemo fills an empty garden with three beds and three seasons of
// history. It goes through the API handlers, so the demo data obeys the same
// rules as anything a user enters. Years are relative to today, so the demo
// keeps working in later semesters.
func (s *Server) SeedDemo() error {
	mux := http.NewServeMux()
	s.Routes(mux)
	call := func(method, path string, payload, out any) error {
		var buf bytes.Buffer
		if payload != nil {
			if err := json.NewEncoder(&buf).Encode(payload); err != nil {
				return err
			}
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(method, path, &buf))
		if rec.Code >= 400 {
			return fmt.Errorf("%s %s: %s", method, path, rec.Body.String())
		}
		if out != nil {
			return json.Unmarshal(rec.Body.Bytes(), out)
		}
		return nil
	}

	var garden struct {
		Beds []Bed `json:"beds"`
	}
	if err := call("GET", "/api/garden", nil, &garden); err != nil {
		return err
	}
	if len(garden.Beds) > 0 {
		return errors.New("the garden already has beds; add -reset to replace them with the demo")
	}

	var plants []Plant
	if err := call("GET", "/api/plants", nil, &plants); err != nil {
		return err
	}
	plantIDs := map[string]int{}
	for _, p := range plants {
		plantIDs[p.Name] = p.ID
	}

	today := s.now()
	y := today.Year()
	thisSeason := time.Date(y, time.April, 15, 0, 0, 0, 0, today.Location())
	if today.Before(thisSeason) {
		thisSeason = today
	}
	current := thisSeason.Format(isoDate)
	ago := func(years int, monthDay string) string {
		return fmt.Sprintf("%d-%s", y-years, monthDay)
	}

	beds := []map[string]any{
		{"name": "Back fence", "x_in": 24, "y_in": 24, "width_in": 96, "height_in": 48},
		{"name": "Side yard", "x_in": 24, "y_in": 108, "width_in": 96, "height_in": 48},
		{"name": "Herb box", "x_in": 168, "y_in": 24, "width_in": 48, "height_in": 48},
	}
	bedIDs := make([]int, len(beds))
	for i, payload := range beds {
		var created Bed
		if err := call("POST", "/api/beds", payload, &created); err != nil {
			return err
		}
		bedIDs[i] = created.ID
	}

	history := []demoPlanting{
		// Two seasons ago
		{0, "Tomato", []string{"A1", "A2", "A3"}, ago(2, "05-01"), ago(2, "10-15")},
		{0, "Pepper", []string{"B1", "B2"}, ago(2, "05-01"), ago(2, "10-15")},
		{0, "Basil", []string{"C1"}, ago(2, "05-01"), ago(2, "09-15")},
		{1, "Zucchini", []string{"A1"}, ago(2, "05-15"), ago(2, "09-30")},
		{1, "Winter squash", []string{"A3"}, ago(2, "05-15"), ago(2, "10-15")},
		// Last season: the tomatoes moved to the side yard
		{0, "Bush bean", []string{"A1", "A2", "A3", "A4"}, ago(1, "04-15"), ago(1, "09-01")},
		{0, "Carrot", []string{"B1", "B2", "B3"}, ago(1, "04-15"), ago(1, "08-15")},
		{1, "Tomato", []string{"A1", "A2", "A3", "A4"}, ago(1, "05-01"), ago(1, "10-15")},
		{1, "Eggplant", []string{"B1"}, ago(1, "05-01"), ago(1, "10-01")},
		{2, "Basil", []string{"A1"}, ago(1, "05-01"), ago(1, "09-30")},
		{2, "Parsley", []string{"A2"}, ago(1, "04-01"), ago(1, "10-30")},
		// This season, still growing
		{0, "Lettuce", []string{"A1", "A2"}, current, ""},
		{0, "Kale", []string{"B1", "B2"}, current, ""},
		{1, "Onion", []string{"A1", "A2", "A3", "A4"}, current, ""},
		{2, "Basil", []string{"A1"}, current, ""},
		{2, "Cilantro", []string{"B1"}, current, ""},
	}

	for _, h := range history {
		for _, square := range h.squares {
			payload := map[string]any{
				"plant_id":   plantIDs[h.plant],
				"cell_row":   int(square[0] - 'A'),
				"cell_col":   int(square[1] - '1'),
				"planted_on": h.plantedOn,
			}
			if h.removedOn != "" {
				payload["removed_on"] = h.removedOn
			}
			path := fmt.Sprintf("/api/beds/%d/plantings", bedIDs[h.bed])
			if err := call("POST", path, payload, nil); err != nil {
				return fmt.Errorf("%s in %s: %w", h.plant, square, err)
			}
		}
	}

	// A sketch for next season that follows the rotation: tomatoes go back to
	// the back fence after three years away, and beans follow the onions.
	sketch := []struct {
		bed     int
		plant   string
		squares []string
	}{
		{0, "Tomato", []string{"A1", "A2", "A3"}},
		{1, "Bush bean", []string{"A1", "A2", "A3", "A4"}},
		{2, "Basil", []string{"A1"}},
	}
	for _, s := range sketch {
		for _, square := range s.squares {
			path := fmt.Sprintf("/api/beds/%d/plan/%d/%d", bedIDs[s.bed], square[0]-'A', square[1]-'1')
			if err := call("PUT", path, map[string]any{"plant_id": plantIDs[s.plant]}, nil); err != nil {
				return fmt.Errorf("planning %s in %s: %w", s.plant, square, err)
			}
		}
	}
	return nil
}
