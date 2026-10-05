package api

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
)

// rotationYears is how long a botanical family should stay out of a bed.
// With 3, a nightshade planted in 2024 means the bed is clear for nightshades
// again in 2027; plantings in 2025 or 2026 get flagged.
//
// Plants from the same season don't count (that's just a bed of tomatoes),
// so only earlier years are checked.
const rotationYears = 3

type RotationConflict struct {
	PlantName string `json:"plant_name"`
	Year      int    `json:"year"`
}

type RotationCheck struct {
	Plant       string             `json:"plant"`
	Family      string             `json:"family"`
	FamilyLabel string             `json:"family_label"`
	OK          bool               `json:"ok"`
	Conflicts   []RotationConflict `json:"conflicts"`
	Message     string             `json:"message,omitempty"`
}

func (s *Server) checkRotation(bedID, plantID int, on string) (RotationCheck, error) {
	plant, err := s.getPlant(plantID)
	if err != nil {
		return RotationCheck{}, err
	}
	year, _ := strconv.Atoi(on[:4]) // on is already a validated ISO date

	rows, err := s.db.Query(
		`SELECT DISTINCT pl.name, CAST(substr(p.planted_on, 1, 4) AS INTEGER) AS year
		   FROM plantings p JOIN plants pl ON pl.id = p.plant_id
		  WHERE p.bed_id = ? AND pl.family = ?
		    AND CAST(substr(p.planted_on, 1, 4) AS INTEGER) BETWEEN ? AND ?
		  ORDER BY year DESC, pl.name`,
		bedID, plant.Family, year-rotationYears+1, year-1,
	)
	if err != nil {
		return RotationCheck{}, err
	}
	defer rows.Close()

	check := RotationCheck{
		Plant:       plant.Name,
		Family:      plant.Family,
		FamilyLabel: plant.FamilyLabel,
		Conflicts:   []RotationConflict{},
	}
	names := map[string]bool{}
	years := map[int]bool{}
	for rows.Next() {
		var c RotationConflict
		if err := rows.Scan(&c.PlantName, &c.Year); err != nil {
			return RotationCheck{}, err
		}
		check.Conflicts = append(check.Conflicts, c)
		names[c.PlantName] = true
		years[c.Year] = true
	}
	if err := rows.Err(); err != nil {
		return RotationCheck{}, err
	}

	check.OK = len(check.Conflicts) == 0
	if !check.OK {
		label := plant.FamilyLabel
		check.Message = fmt.Sprintf(
			"%s from the %s grew in this bed in %s. Keeping the %s out of a bed for %d years cuts down on soil disease and worn-out soil.",
			joinList(sortedNames(names)), label, joinList(sortedYears(years)), label, rotationYears)
	}
	return check, nil
}

// GET /api/beds/{id}/rotation-check?plant_id=ID&on=DATE
func (s *Server) rotationCheck(w http.ResponseWriter, r *http.Request) error {
	bed, err := s.bedFromPath(r)
	if err != nil {
		return err
	}
	plantID, _ := strconv.Atoi(r.URL.Query().Get("plant_id"))
	on := r.URL.Query().Get("on")
	if on == "" {
		on = s.today()
	}
	on, err = parseDate(on, "on")
	if err != nil {
		return err
	}

	check, err := s.checkRotation(bed.ID, plantID, on)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, check)
}

// joinList writes ["a", "b", "c"] as "a, b and c".
func joinList(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

func sortedNames(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for name := range set {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func sortedYears(set map[int]bool) []string {
	years := make([]int, 0, len(set))
	for y := range set {
		years = append(years, y)
	}
	sort.Ints(years)
	out := make([]string, len(years))
	for i, y := range years {
		out[i] = strconv.Itoa(y)
	}
	return out
}
