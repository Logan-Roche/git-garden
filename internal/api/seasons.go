package api

import (
	"database/sql"
	"net/http"
	"strconv"
)

// Timeline is the span of days the garden has a record for, which the season
// slider uses as its range.
type Timeline struct {
	First   string `json:"first"`   // earliest planting, or today
	Last    string `json:"last"`    // latest planting or pull, or today
	Seasons []int  `json:"seasons"` // every year from First to Last
}

// GET /api/timeline
func (s *Server) timeline(w http.ResponseWriter, r *http.Request) error {
	g, err := s.theGarden()
	if err != nil {
		return err
	}
	var first, lastPlanted, lastRemoved sql.NullString
	err = s.db.QueryRow(
		`SELECT MIN(p.planted_on), MAX(p.planted_on), MAX(p.removed_on)
		   FROM plantings p JOIN beds b ON b.id = p.bed_id
		  WHERE b.garden_id = ?`,
		g.ID,
	).Scan(&first, &lastPlanted, &lastRemoved)
	if err != nil {
		return err
	}

	today := s.today()
	t := Timeline{First: today, Last: today, Seasons: []int{}}
	if first.Valid && first.String < t.First {
		t.First = first.String
	}
	for _, d := range []sql.NullString{lastPlanted, lastRemoved} {
		if d.Valid && d.String > t.Last {
			t.Last = d.String
		}
	}

	firstYear, _ := strconv.Atoi(t.First[:4])
	lastYear, _ := strconv.Atoi(t.Last[:4])
	for y := firstYear; y <= lastYear; y++ {
		t.Seasons = append(t.Seasons, y)
	}
	return writeJSON(w, http.StatusOK, t)
}
