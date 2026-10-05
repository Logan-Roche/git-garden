package db

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func mustExec(t *testing.T, conn *sql.DB, query string) {
	t.Helper()
	if _, err := conn.Exec(query); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

// openWithPlanting returns a fresh database with one bed and one tomato in it.
func openWithPlanting(t *testing.T) *sql.DB {
	t.Helper()
	conn, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })

	mustExec(t, conn, `INSERT INTO beds (garden_id, name, x_in, y_in, width_in, height_in)
		VALUES (1, 'Bed 1', 0, 0, 96, 48)`)
	mustExec(t, conn, `INSERT INTO plantings (bed_id, cell_row, cell_col, plant_id, planted_on)
		VALUES (1, 0, 0, (SELECT id FROM plants WHERE name = 'Tomato'), '2025-05-01')`)
	return conn
}

func TestCatalogIsSeeded(t *testing.T) {
	conn := openWithPlanting(t)
	var n int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM plants`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n < 40 {
		t.Fatalf("expected at least 40 plants, got %d", n)
	}
}

func TestOpeningAgainDoesNotDuplicate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	first.Close()

	conn, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })

	var gardens, plants int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM gardens`).Scan(&gardens); err != nil {
		t.Fatal(err)
	}
	if err := conn.QueryRow(`SELECT COUNT(*) FROM plants`).Scan(&plants); err != nil {
		t.Fatal(err)
	}
	if gardens != 1 || plants != 45 {
		t.Fatalf("got %d gardens and %d plants, want 1 and 45", gardens, plants)
	}
}

func TestDeleteIsRefused(t *testing.T) {
	conn := openWithPlanting(t)
	if _, err := conn.Exec(`DELETE FROM plantings`); err == nil {
		t.Fatal("expected the delete to be refused")
	}
}

func TestRewritingHistoryIsRefused(t *testing.T) {
	conn := openWithPlanting(t)
	if _, err := conn.Exec(`UPDATE plantings SET planted_on = '2024-05-01'`); err == nil {
		t.Fatal("expected changing planted_on to be refused")
	}
}

func TestClosingOnceIsAllowedTwiceIsNot(t *testing.T) {
	conn := openWithPlanting(t)
	mustExec(t, conn, `UPDATE plantings SET removed_on = '2025-10-01'`)
	if _, err := conn.Exec(`UPDATE plantings SET removed_on = '2025-11-01'`); err == nil {
		t.Fatal("expected a second removal date to be refused")
	}
}

func TestRemovedBeforePlantedIsRefused(t *testing.T) {
	conn := openWithPlanting(t)
	if _, err := conn.Exec(`UPDATE plantings SET removed_on = '2025-01-01'`); err == nil {
		t.Fatal("expected a removal date before the planting date to be refused")
	}
}
