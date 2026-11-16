// Package api is Git Garden's JSON API.
package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"
)

// foot is the size of one planting square, in inches.
const foot = 12

// Server holds what the handlers need.
type Server struct {
	db  *sql.DB
	now func() time.Time // swapped out in tests
}

func New(db *sql.DB) *Server {
	return &Server{db: db, now: time.Now}
}

// Routes registers every API endpoint on mux.
func (s *Server) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/health", s.wrap(s.health))
	mux.HandleFunc("GET /api/plants", s.wrap(s.listPlants))

	mux.HandleFunc("GET /api/garden", s.wrap(s.getGarden))
	mux.HandleFunc("POST /api/beds", s.wrap(s.createBed))
	mux.HandleFunc("PATCH /api/beds/{id}", s.wrap(s.updateBed))

	mux.HandleFunc("GET /api/plantings", s.wrap(s.listPlantings))
	mux.HandleFunc("GET /api/timeline", s.wrap(s.timeline))
	mux.HandleFunc("GET /api/compare", s.wrap(s.compare))
	mux.HandleFunc("GET /api/beds/{id}/squares/{row}/{col}/history", s.wrap(s.squareHistory))
	mux.HandleFunc("POST /api/beds/{id}/plantings", s.wrap(s.addPlanting))
	mux.HandleFunc("POST /api/plantings/{id}/remove", s.wrap(s.pullPlanting))

	mux.HandleFunc("GET /api/beds/{id}/rotation-check", s.wrap(s.rotationCheck))

	mux.HandleFunc("GET /api/plan", s.wrap(s.getPlan))
	mux.HandleFunc("DELETE /api/plan", s.wrap(s.clearPlan))
	mux.HandleFunc("POST /api/plan/plant", s.wrap(s.plantPlan))
	mux.HandleFunc("PUT /api/beds/{id}/plan/{row}/{col}", s.wrap(s.setPlanSquare))
	mux.HandleFunc("DELETE /api/beds/{id}/plan/{row}/{col}", s.wrap(s.clearPlanSquare))
}

// apiError is an error the user should see, with the HTTP status to send.
type apiError struct {
	status  int
	message string
}

func (e *apiError) Error() string { return e.message }

func fail(status int, format string, args ...any) error {
	return &apiError{status: status, message: fmt.Sprintf(format, args...)}
}

// handler is an http.HandlerFunc that can return an error.
type handler func(w http.ResponseWriter, r *http.Request) error

// wrap turns a handler into an http.HandlerFunc. User-facing errors become
// {"error": "..."} with their status; anything else is logged and becomes a 500.
func (s *Server) wrap(h handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := h(w, r)
		if err == nil {
			return
		}
		var ae *apiError
		if errors.As(err, &ae) {
			writeJSON(w, ae.status, map[string]string{"error": ae.message})
			return
		}
		log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
		writeJSON(w, http.StatusInternalServerError,
			map[string]string{"error": "Something went wrong on the server."})
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
	return nil
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) error {
	return writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

type Plant struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Family      string `json:"family"`
	FamilyLabel string `json:"family_label"`
}

func (s *Server) listPlants(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.db.Query(
		`SELECT id, name, family, family_label FROM plants ORDER BY family_label, name`)
	if err != nil {
		return err
	}
	defer rows.Close()

	plants := []Plant{}
	for rows.Next() {
		var p Plant
		if err := rows.Scan(&p.ID, &p.Name, &p.Family, &p.FamilyLabel); err != nil {
			return err
		}
		plants = append(plants, p)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, plants)
}

func (s *Server) getPlant(id int) (Plant, error) {
	var p Plant
	err := s.db.QueryRow(`SELECT id, name, family, family_label FROM plants WHERE id = ?`, id).
		Scan(&p.ID, &p.Name, &p.Family, &p.FamilyLabel)
	if errors.Is(err, sql.ErrNoRows) {
		return p, fail(http.StatusBadRequest, "Pick a plant from the list.")
	}
	return p, err
}
