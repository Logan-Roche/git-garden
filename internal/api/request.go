package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

const isoDate = "2006-01-02"

// body is a JSON object whose fields are decoded on demand, so handlers can
// tell a missing field from a zero value.
type body map[string]json.RawMessage

func readBody(r *http.Request) (body, error) {
	b := body{}
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil && !errors.Is(err, io.EOF) {
		return nil, fail(http.StatusBadRequest, "The request body must be a JSON object.")
	}
	if b == nil { // the body was "null"
		b = body{}
	}
	return b, nil
}

// has reports whether key is present and not null.
func (b body) has(key string) bool {
	raw, ok := b[key]
	return ok && string(raw) != "null"
}

func (b body) intField(key string) (int, error) {
	var n int
	if !b.has(key) || json.Unmarshal(b[key], &n) != nil {
		return 0, fail(http.StatusBadRequest, "%s must be a whole number.", key)
	}
	return n, nil
}

// textField returns "" when the field is missing or null.
func (b body) textField(key string) (string, error) {
	if !b.has(key) {
		return "", nil
	}
	var s string
	if err := json.Unmarshal(b[key], &s); err != nil {
		return "", fail(http.StatusBadRequest, "%s must be text.", key)
	}
	return s, nil
}

// dateField returns a normalized ISO date, or "" when the field is missing,
// null or empty. label is the name used in error messages.
func (b body) dateField(key, label string) (string, error) {
	if !b.has(key) {
		return "", nil
	}
	var s string
	if err := json.Unmarshal(b[key], &s); err != nil {
		return "", fail(http.StatusBadRequest, "%s must be a date like 2026-04-15.", label)
	}
	if s == "" {
		return "", nil
	}
	return parseDate(s, label)
}

func parseDate(value, label string) (string, error) {
	if value == "" {
		return "", fail(http.StatusBadRequest, "%s is required.", label)
	}
	d, err := time.Parse(isoDate, value)
	if err != nil {
		return "", fail(http.StatusBadRequest, "%s must be a date like 2026-04-15.", label)
	}
	return d.Format(isoDate), nil
}

func (s *Server) today() string {
	return s.now().Format(isoDate)
}

// squareLabel turns row 0, column 0 into "A1", like a seed tray.
func squareLabel(row, col int) string {
	return fmt.Sprintf("%c%d", 'A'+row, col+1)
}

// pathInt reads a non-negative whole number from a URL path segment.
func pathInt(r *http.Request, name string) (int, error) {
	n, err := strconv.Atoi(r.PathValue(name))
	if err != nil || n < 0 {
		return 0, fail(http.StatusNotFound, "Not found.")
	}
	return n, nil
}
