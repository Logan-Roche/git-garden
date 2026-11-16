package api

import (
	"database/sql"
	"net/http"
	"sort"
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

// SquareChange is one square that holds something different on the two days
// being compared. Kind is "added" (empty before), "removed" (empty after) or
// "changed" (a different planting, even if it's the same plant again).
type SquareChange struct {
	BedID   int       `json:"bed_id"`
	BedName string    `json:"bed_name"`
	Square  string    `json:"square"`
	CellRow int       `json:"cell_row"`
	CellCol int       `json:"cell_col"`
	Kind    string    `json:"kind"`
	Before  *Planting `json:"before"`
	After   *Planting `json:"after"`
}

type Comparison struct {
	From    string         `json:"from"`
	To      string         `json:"to"`
	Before  []Planting     `json:"before"`
	After   []Planting     `json:"after"`
	Changes []SquareChange `json:"changes"`
}

type squareKey struct{ bed, row, col int }

// GET /api/compare?from=DATE&to=DATE
//
// Both sides are the ordinary point-in-time query; the comparison just lines
// them up square by square.
func (s *Server) compare(w http.ResponseWriter, r *http.Request) error {
	from, err := parseDate(r.URL.Query().Get("from"), "The first date")
	if err != nil {
		return err
	}
	to, err := parseDate(r.URL.Query().Get("to"), "The second date")
	if err != nil {
		return err
	}
	before, err := s.plantingsOn(from, 0)
	if err != nil {
		return err
	}
	after, err := s.plantingsOn(to, 0)
	if err != nil {
		return err
	}
	bedNames, err := s.bedNames()
	if err != nil {
		return err
	}

	bySquare := func(list []Planting) map[squareKey]*Planting {
		m := make(map[squareKey]*Planting, len(list))
		for i := range list {
			p := &list[i]
			m[squareKey{p.BedID, p.CellRow, p.CellCol}] = p
		}
		return m
	}
	was, now := bySquare(before), bySquare(after)

	keys := make([]squareKey, 0, len(was)+len(now))
	for k := range was {
		keys = append(keys, k)
	}
	for k := range now {
		if was[k] == nil {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if a.bed != b.bed {
			return a.bed < b.bed
		}
		if a.row != b.row {
			return a.row < b.row
		}
		return a.col < b.col
	})

	changes := []SquareChange{}
	for _, k := range keys {
		c := SquareChange{
			BedID: k.bed, BedName: bedNames[k.bed], Square: squareLabel(k.row, k.col),
			CellRow: k.row, CellCol: k.col, Before: was[k], After: now[k],
		}
		switch {
		case c.Before == nil:
			c.Kind = "added"
		case c.After == nil:
			c.Kind = "removed"
		case c.Before.ID != c.After.ID:
			c.Kind = "changed"
		default:
			continue // the same plant, still growing
		}
		changes = append(changes, c)
	}

	return writeJSON(w, http.StatusOK, Comparison{
		From: from, To: to, Before: before, After: after, Changes: changes,
	})
}

func (s *Server) bedNames() (map[int]string, error) {
	rows, err := s.db.Query(`SELECT id, name FROM beds`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	names := map[int]string{}
	for rows.Next() {
		var id int
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		names[id] = name
	}
	return names, rows.Err()
}
