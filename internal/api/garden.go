package api

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

const maxBedIn = 20 * foot

type Garden struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	WidthIn  int    `json:"width_in"`
	HeightIn int    `json:"height_in"`
}

// Bed positions and sizes are in inches. Sizes are whole feet, and each
// square foot is one planting square.
type Bed struct {
	ID       int    `json:"id"`
	GardenID int    `json:"garden_id"`
	Name     string `json:"name"`
	XIn      int    `json:"x_in"`
	YIn      int    `json:"y_in"`
	WidthIn  int    `json:"width_in"`
	HeightIn int    `json:"height_in"`
	Rows     int    `json:"rows"`
	Cols     int    `json:"cols"`
}

// scanner is satisfied by both *sql.Row and *sql.Rows.
type scanner interface {
	Scan(dest ...any) error
}

const bedColumns = `id, garden_id, name, x_in, y_in, width_in, height_in`

func scanBed(row scanner) (Bed, error) {
	var b Bed
	if err := row.Scan(&b.ID, &b.GardenID, &b.Name, &b.XIn, &b.YIn, &b.WidthIn, &b.HeightIn); err != nil {
		return b, err
	}
	b.Rows = b.HeightIn / foot
	b.Cols = b.WidthIn / foot
	return b, nil
}

// theGarden returns the single garden this MVP supports.
func (s *Server) theGarden() (Garden, error) {
	var g Garden
	err := s.db.QueryRow(`SELECT id, name, width_in, height_in FROM gardens ORDER BY id LIMIT 1`).
		Scan(&g.ID, &g.Name, &g.WidthIn, &g.HeightIn)
	return g, err
}

func (s *Server) getBed(id int) (Bed, error) {
	b, err := scanBed(s.db.QueryRow(`SELECT `+bedColumns+` FROM beds WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return b, fail(http.StatusNotFound, "That bed doesn't exist.")
	}
	return b, err
}

func (s *Server) bedFromPath(r *http.Request) (Bed, error) {
	id, err := pathInt(r, "id")
	if err != nil {
		return Bed{}, err
	}
	return s.getBed(id)
}

type geometry struct{ x, y, w, h int }

// readGeometry overwrites any of x_in, y_in, width_in and height_in that the
// request body includes.
func readGeometry(b body, geo *geometry) error {
	fields := []struct {
		key string
		dst *int
	}{{"x_in", &geo.x}, {"y_in", &geo.y}, {"width_in", &geo.w}, {"height_in", &geo.h}}

	for _, f := range fields {
		if _, present := b[f.key]; !present {
			continue
		}
		v, err := b.intField(f.key)
		if err != nil {
			return err
		}
		*f.dst = v
	}
	return nil
}

func validateGeometry(g Garden, geo geometry) error {
	sides := []struct {
		size  int
		label string
	}{{geo.w, "Width"}, {geo.h, "Length"}}

	for _, side := range sides {
		if side.size < foot || side.size > maxBedIn || side.size%foot != 0 {
			return fail(http.StatusBadRequest, "%s must be whole feet, between 1 and 20.", side.label)
		}
	}
	if geo.x < 0 || geo.y < 0 || geo.x+geo.w > g.WidthIn || geo.y+geo.h > g.HeightIn {
		return fail(http.StatusBadRequest, "The bed has to fit inside the garden.")
	}
	return nil
}

// GET /api/garden
func (s *Server) getGarden(w http.ResponseWriter, r *http.Request) error {
	g, err := s.theGarden()
	if err != nil {
		return err
	}
	rows, err := s.db.Query(`SELECT `+bedColumns+` FROM beds WHERE garden_id = ? ORDER BY id`, g.ID)
	if err != nil {
		return err
	}
	defer rows.Close()

	beds := []Bed{}
	for rows.Next() {
		b, err := scanBed(rows)
		if err != nil {
			return err
		}
		beds = append(beds, b)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, struct {
		Garden
		Beds []Bed `json:"beds"`
	}{g, beds})
}

// POST /api/beds
func (s *Server) createBed(w http.ResponseWriter, r *http.Request) error {
	g, err := s.theGarden()
	if err != nil {
		return err
	}
	b, err := readBody(r)
	if err != nil {
		return err
	}

	geo := geometry{x: foot, y: foot, w: 8 * foot, h: 4 * foot}
	if err := readGeometry(b, &geo); err != nil {
		return err
	}
	if err := validateGeometry(g, geo); err != nil {
		return err
	}

	name, err := b.textField("name")
	if err != nil {
		return err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		var count int
		if err := s.db.QueryRow(`SELECT COUNT(*) FROM beds WHERE garden_id = ?`, g.ID).Scan(&count); err != nil {
			return err
		}
		name = fmt.Sprintf("Bed %d", count+1)
	}

	res, err := s.db.Exec(
		`INSERT INTO beds (garden_id, name, x_in, y_in, width_in, height_in) VALUES (?, ?, ?, ?, ?, ?)`,
		g.ID, name, geo.x, geo.y, geo.w, geo.h,
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	bed, err := s.getBed(int(id))
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusCreated, bed)
}

// PATCH /api/beds/{id}
func (s *Server) updateBed(w http.ResponseWriter, r *http.Request) error {
	g, err := s.theGarden()
	if err != nil {
		return err
	}
	bed, err := s.bedFromPath(r)
	if err != nil {
		return err
	}
	b, err := readBody(r)
	if err != nil {
		return err
	}

	name := bed.Name
	if _, present := b["name"]; present {
		name, err = b.textField("name")
		if err != nil {
			return err
		}
		name = strings.TrimSpace(name)
		if name == "" {
			return fail(http.StatusBadRequest, "Give the bed a name.")
		}
	}

	geo := geometry{x: bed.XIn, y: bed.YIn, w: bed.WidthIn, h: bed.HeightIn}
	if err := readGeometry(b, &geo); err != nil {
		return err
	}
	if err := validateGeometry(g, geo); err != nil {
		return err
	}

	// Shrinking a bed can't cut through plants that are still in the ground,
	// and plantings can't be deleted, so the resize is refused instead.
	var row, col int
	var plantName string
	err = s.db.QueryRow(
		`SELECT p.cell_row, p.cell_col, pl.name
		   FROM plantings p JOIN plants pl ON pl.id = p.plant_id
		  WHERE p.bed_id = ? AND p.removed_on IS NULL
		    AND (p.cell_row >= ? OR p.cell_col >= ?)
		  ORDER BY p.cell_row, p.cell_col
		  LIMIT 1`,
		bed.ID, geo.h/foot, geo.w/foot,
	).Scan(&row, &col, &plantName)
	switch {
	case err == nil:
		return fail(http.StatusConflict,
			"%s is still growing in square %s. Pull it before making the bed that small.",
			plantName, squareLabel(row, col))
	case !errors.Is(err, sql.ErrNoRows):
		return err
	}

	if _, err := s.db.Exec(
		`UPDATE beds SET name = ?, x_in = ?, y_in = ?, width_in = ?, height_in = ? WHERE id = ?`,
		name, geo.x, geo.y, geo.w, geo.h, bed.ID,
	); err != nil {
		return err
	}
	// The sketch for next season is only a draft, so squares that no longer
	// fit are simply dropped.
	if _, err := s.db.Exec(
		`DELETE FROM planned_plantings WHERE bed_id = ? AND (cell_row >= ? OR cell_col >= ?)`,
		bed.ID, geo.h/foot, geo.w/foot,
	); err != nil {
		return err
	}
	updated, err := s.getBed(bed.ID)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, updated)
}
