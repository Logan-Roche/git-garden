package api

import (
	"errors"
	"net/http"
)

// PlanItem is one square of the sketch for next season.
type PlanItem struct {
	ID          int    `json:"id"`
	BedID       int    `json:"bed_id"`
	BedName     string `json:"bed_name"`
	CellRow     int    `json:"cell_row"`
	CellCol     int    `json:"cell_col"`
	PlantID     int    `json:"plant_id"`
	PlantName   string `json:"plant_name"`
	Family      string `json:"family"`
	FamilyLabel string `json:"family_label"`
}

func (s *Server) planItems(gardenID int) ([]PlanItem, error) {
	rows, err := s.db.Query(
		`SELECT i.id, i.bed_id, b.name, i.cell_row, i.cell_col,
		        i.plant_id, pl.name, pl.family, pl.family_label
		   FROM planned_plantings i
		   JOIN beds b ON b.id = i.bed_id
		   JOIN plants pl ON pl.id = i.plant_id
		  WHERE b.garden_id = ?
		  ORDER BY i.bed_id, i.cell_row, i.cell_col`,
		gardenID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []PlanItem{}
	for rows.Next() {
		var it PlanItem
		if err := rows.Scan(&it.ID, &it.BedID, &it.BedName, &it.CellRow, &it.CellCol,
			&it.PlantID, &it.PlantName, &it.Family, &it.FamilyLabel); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

// squareFromPath reads /api/beds/{id}/plan/{row}/{col} and checks the square
// is inside the bed.
func (s *Server) squareFromPath(r *http.Request) (Bed, int, int, error) {
	bed, err := s.bedFromPath(r)
	if err != nil {
		return bed, 0, 0, err
	}
	row, err := pathInt(r, "row")
	if err != nil {
		return bed, 0, 0, err
	}
	col, err := pathInt(r, "col")
	if err != nil {
		return bed, 0, 0, err
	}
	if row >= bed.Rows || col >= bed.Cols {
		return bed, 0, 0, fail(http.StatusBadRequest, "That square isn't in this bed.")
	}
	return bed, row, col, nil
}

// GET /api/plan
func (s *Server) getPlan(w http.ResponseWriter, r *http.Request) error {
	g, err := s.theGarden()
	if err != nil {
		return err
	}
	items, err := s.planItems(g.ID)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, items)
}

// PUT /api/beds/{id}/plan/{row}/{col}  {"plant_id": ID}
//
// Sets what's planned for one square, replacing any earlier idea for it.
func (s *Server) setPlanSquare(w http.ResponseWriter, r *http.Request) error {
	bed, row, col, err := s.squareFromPath(r)
	if err != nil {
		return err
	}
	b, err := readBody(r)
	if err != nil {
		return err
	}
	plantID, err := b.intField("plant_id")
	if err != nil {
		return fail(http.StatusBadRequest, "Pick a plant from the list.")
	}
	plant, err := s.getPlant(plantID)
	if err != nil {
		return err
	}

	if _, err := s.db.Exec(
		`INSERT INTO planned_plantings (bed_id, cell_row, cell_col, plant_id) VALUES (?, ?, ?, ?)
		 ON CONFLICT (bed_id, cell_row, cell_col) DO UPDATE SET plant_id = excluded.plant_id`,
		bed.ID, row, col, plant.ID,
	); err != nil {
		return err
	}

	items, err := s.planItems(bed.GardenID)
	if err != nil {
		return err
	}
	for _, it := range items {
		if it.BedID == bed.ID && it.CellRow == row && it.CellCol == col {
			return writeJSON(w, http.StatusOK, it)
		}
	}
	return errors.New("planned square vanished after saving")
}

// DELETE /api/beds/{id}/plan/{row}/{col}
func (s *Server) clearPlanSquare(w http.ResponseWriter, r *http.Request) error {
	bed, row, col, err := s.squareFromPath(r)
	if err != nil {
		return err
	}
	if _, err := s.db.Exec(
		`DELETE FROM planned_plantings WHERE bed_id = ? AND cell_row = ? AND cell_col = ?`,
		bed.ID, row, col,
	); err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// DELETE /api/plan
func (s *Server) clearPlan(w http.ResponseWriter, r *http.Request) error {
	g, err := s.theGarden()
	if err != nil {
		return err
	}
	if _, err := s.db.Exec(
		`DELETE FROM planned_plantings WHERE bed_id IN (SELECT id FROM beds WHERE garden_id = ?)`,
		g.ID,
	); err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// PlantedPlan reports what planting the sketch did.
type PlantedPlan struct {
	Planted int `json:"planted"` // new plantings recorded
	Pulled  int `json:"pulled"`  // plants that came out to make room
	Kept    int `json:"kept"`    // squares already growing the planned plant
}

// POST /api/plan/plant  {"planted_on": DATE}
//
// The sketch goes in the ground: every planned square becomes a planting on
// that day. Whatever was growing in the square comes out the same day, unless
// it's the plant that was planned, which just keeps growing. It all happens
// in one transaction, so a problem with any square leaves everything as it was.
func (s *Server) plantPlan(w http.ResponseWriter, r *http.Request) error {
	g, err := s.theGarden()
	if err != nil {
		return err
	}
	b, err := readBody(r)
	if err != nil {
		return err
	}
	on, err := b.dateField("planted_on", "Planting date")
	if err != nil {
		return err
	}
	if on == "" {
		on = s.today()
	}

	items, err := s.planItems(g.ID)
	if err != nil {
		return err
	}
	if len(items) == 0 {
		return fail(http.StatusBadRequest, "Nothing is planned yet. Sketch some squares first.")
	}

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var result PlantedPlan
	for _, it := range items {
		where := it.BedName + " " + squareLabel(it.CellRow, it.CellCol)
		growing, err := queryPlantingsIn(tx,
			selectPlantings+` WHERE p.bed_id = ? AND p.cell_row = ? AND p.cell_col = ? AND `+inGroundOn,
			it.BedID, it.CellRow, it.CellCol, on, on,
		)
		if err != nil {
			return err
		}
		if len(growing) > 0 {
			current := growing[0]
			if current.PlantID == it.PlantID {
				result.Kept++
				continue
			}
			if current.PlantedOn == on {
				return fail(http.StatusConflict,
					"%s went into %s on that same day. Pick a later date, or change the plan for that square.",
					current.PlantName, where)
			}
			if _, err := tx.Exec(`UPDATE plantings SET removed_on = ? WHERE id = ?`, on, current.ID); err != nil {
				return err
			}
			result.Pulled++
		}

		if _, err := insertPlanting(tx, it.BedID, it.CellRow, it.CellCol, it.PlantID, on, "", ""); err != nil {
			var ae *apiError
			if errors.As(err, &ae) {
				return fail(ae.status, "%s: %s", it.BedName, ae.message)
			}
			return err
		}
		result.Planted++
	}

	if _, err := tx.Exec(
		`DELETE FROM planned_plantings WHERE bed_id IN (SELECT id FROM beds WHERE garden_id = ?)`,
		g.ID,
	); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, result)
}
