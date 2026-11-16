package api

import (
	"database/sql"
	"net/http"
	"strconv"
)

// inGroundOn is the one query behind every view of the garden over time:
// what was in the ground on a given day. Today's garden, any past season and
// a side-by-side comparison are all this predicate with a different date.
// It takes the date as two arguments.
const inGroundOn = `p.planted_on <= ? AND (p.removed_on IS NULL OR p.removed_on > ?)`

const selectPlantings = `
	SELECT p.id, p.bed_id, p.cell_row, p.cell_col, p.plant_id,
	       p.planted_on, p.removed_on, p.notes,
	       pl.name, pl.family, pl.family_label
	  FROM plantings p
	  JOIN plants pl ON pl.id = p.plant_id`

// forever stands in for "no end date" when comparing date ranges.
const forever = "9999-12-31"

type Planting struct {
	ID          int     `json:"id"`
	BedID       int     `json:"bed_id"`
	CellRow     int     `json:"cell_row"`
	CellCol     int     `json:"cell_col"`
	PlantID     int     `json:"plant_id"`
	PlantedOn   string  `json:"planted_on"`
	RemovedOn   *string `json:"removed_on"` // nil while still in the ground
	Notes       *string `json:"notes"`
	PlantName   string  `json:"plant_name"`
	Family      string  `json:"family"`
	FamilyLabel string  `json:"family_label"`
}

func scanPlanting(row scanner) (Planting, error) {
	var p Planting
	var removed, notes sql.NullString
	err := row.Scan(&p.ID, &p.BedID, &p.CellRow, &p.CellCol, &p.PlantID,
		&p.PlantedOn, &removed, &notes, &p.PlantName, &p.Family, &p.FamilyLabel)
	if err != nil {
		return p, err
	}
	if removed.Valid {
		p.RemovedOn = &removed.String
	}
	if notes.Valid {
		p.Notes = &notes.String
	}
	return p, nil
}

// dbtx is satisfied by both *sql.DB and *sql.Tx, so the same code can run on
// its own or as one step of a transaction.
type dbtx interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

// queryPlantings runs a query built on selectPlantings and reads every row.
func (s *Server) queryPlantings(query string, args ...any) ([]Planting, error) {
	return queryPlantingsIn(s.db, query, args...)
}

func queryPlantingsIn(q dbtx, query string, args ...any) ([]Planting, error) {
	rows, err := q.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	found := []Planting{}
	for rows.Next() {
		p, err := scanPlanting(rows)
		if err != nil {
			return nil, err
		}
		found = append(found, p)
	}
	return found, rows.Err()
}

func (s *Server) plantingByID(id int) (Planting, error) {
	found, err := s.queryPlantings(selectPlantings+` WHERE p.id = ?`, id)
	if err != nil {
		return Planting{}, err
	}
	if len(found) == 0 {
		return Planting{}, fail(http.StatusNotFound, "That planting doesn't exist.")
	}
	return found[0], nil
}

// plantingsOn returns everything in the ground on the given day. A bedID of
// 0 means every bed.
func (s *Server) plantingsOn(on string, bedID int) ([]Planting, error) {
	g, err := s.theGarden()
	if err != nil {
		return nil, err
	}
	query := selectPlantings + ` JOIN beds b ON b.id = p.bed_id WHERE b.garden_id = ? AND ` + inGroundOn
	args := []any{g.ID, on, on}
	if bedID != 0 {
		query += ` AND p.bed_id = ?`
		args = append(args, bedID)
	}
	return s.queryPlantings(query+` ORDER BY p.bed_id, p.cell_row, p.cell_col`, args...)
}

// GET /api/plantings?on=DATE&bed_id=ID
func (s *Server) listPlantings(w http.ResponseWriter, r *http.Request) error {
	on := r.URL.Query().Get("on")
	if on == "" {
		on = s.today()
	}
	on, err := parseDate(on, "on")
	if err != nil {
		return err
	}
	bedID, _ := strconv.Atoi(r.URL.Query().Get("bed_id"))

	found, err := s.plantingsOn(on, bedID)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, found)
}

// GET /api/beds/{id}/squares/{row}/{col}/history
func (s *Server) squareHistory(w http.ResponseWriter, r *http.Request) error {
	bed, err := s.bedFromPath(r)
	if err != nil {
		return err
	}
	row, err := pathInt(r, "row")
	if err != nil {
		return err
	}
	col, err := pathInt(r, "col")
	if err != nil {
		return err
	}

	found, err := s.queryPlantings(
		selectPlantings+` WHERE p.bed_id = ? AND p.cell_row = ? AND p.cell_col = ?
		  ORDER BY p.planted_on DESC, p.id DESC`,
		bed.ID, row, col,
	)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, map[string]any{
		"square":    squareLabel(row, col),
		"plantings": found,
	})
}

// POST /api/beds/{id}/plantings
func (s *Server) addPlanting(w http.ResponseWriter, r *http.Request) error {
	bed, err := s.bedFromPath(r)
	if err != nil {
		return err
	}
	b, err := readBody(r)
	if err != nil {
		return err
	}

	row, rowErr := b.intField("cell_row")
	col, colErr := b.intField("cell_col")
	if rowErr != nil || colErr != nil {
		return fail(http.StatusBadRequest, "Pick a square to plant in.")
	}
	if row < 0 || row >= bed.Rows || col < 0 || col >= bed.Cols {
		return fail(http.StatusBadRequest, "That square isn't in this bed.")
	}

	plantID, err := b.intField("plant_id")
	if err != nil {
		return fail(http.StatusBadRequest, "Pick a plant from the list.")
	}
	plant, err := s.getPlant(plantID)
	if err != nil {
		return err
	}

	plantedOn, err := b.dateField("planted_on", "Planting date")
	if err != nil {
		return err
	}
	if plantedOn == "" {
		return fail(http.StatusBadRequest, "Planting date is required.")
	}
	removedOn, err := b.dateField("removed_on", "Removal date")
	if err != nil {
		return err
	}
	if removedOn != "" && removedOn < plantedOn {
		return fail(http.StatusBadRequest, "A plant can't come out before it went in.")
	}

	notes, err := b.textField("notes")
	if err != nil {
		return err
	}

	id, err := insertPlanting(s.db, bed.ID, row, col, plant.ID, plantedOn, removedOn, notes)
	if err != nil {
		return err
	}
	created, err := s.plantingByID(id)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusCreated, created)
}

// insertPlanting records a planting in one square, after making sure it
// doesn't overlap anything else that square has held. removedOn and notes may
// be "". The square and dates must already be valid. Returns the new row's id.
func insertPlanting(q dbtx, bedID, row, col, plantID int, plantedOn, removedOn, notes string) (int, error) {
	// A square holds one planting at a time. Check the new date range against
	// every existing one in the square, past or future.
	end := forever
	if removedOn != "" {
		end = removedOn
	}
	clashes, err := queryPlantingsIn(q,
		selectPlantings+` WHERE p.bed_id = ? AND p.cell_row = ? AND p.cell_col = ?
		  AND p.planted_on < ? AND (p.removed_on IS NULL OR p.removed_on > ?)
		  ORDER BY p.planted_on
		  LIMIT 1`,
		bedID, row, col, end, plantedOn,
	)
	if err != nil {
		return 0, err
	}
	if len(clashes) > 0 {
		c := clashes[0]
		where := squareLabel(row, col)
		if c.PlantedOn <= plantedOn {
			return 0, fail(http.StatusConflict,
				"Square %s already has %s on that date. Pull it first.", where, c.PlantName)
		}
		return 0, fail(http.StatusConflict,
			"%s goes into square %s on %s. Add older seasons in order, pulling each plant before the next one goes in.",
			c.PlantName, where, c.PlantedOn)
	}

	res, err := q.Exec(
		`INSERT INTO plantings (bed_id, cell_row, cell_col, plant_id, planted_on, removed_on, notes)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		bedID, row, col, plantID, plantedOn, nullIfEmpty(removedOn), nullIfEmpty(notes),
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return int(id), err
}

// POST /api/plantings/{id}/remove
func (s *Server) pullPlanting(w http.ResponseWriter, r *http.Request) error {
	id, err := pathInt(r, "id")
	if err != nil {
		return err
	}
	p, err := s.plantingByID(id)
	if err != nil {
		return err
	}
	if p.RemovedOn != nil {
		return fail(http.StatusConflict, "%s was already pulled on %s.", p.PlantName, *p.RemovedOn)
	}

	b, err := readBody(r)
	if err != nil {
		return err
	}
	removedOn, err := b.dateField("removed_on", "Removal date")
	if err != nil {
		return err
	}
	if removedOn == "" {
		removedOn = s.today()
	}
	if removedOn < p.PlantedOn {
		return fail(http.StatusBadRequest,
			"%s went in on %s, so it can't come out before then.", p.PlantName, p.PlantedOn)
	}

	if _, err := s.db.Exec(`UPDATE plantings SET removed_on = ? WHERE id = ?`, removedOn, p.ID); err != nil {
		return err
	}
	updated, err := s.plantingByID(p.ID)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, updated)
}

// nullIfEmpty stores "" as NULL.
func nullIfEmpty(v string) any {
	if v == "" {
		return nil
	}
	return v
}
