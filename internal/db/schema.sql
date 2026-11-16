-- Git Garden schema.
--
-- The garden's history lives entirely in `plantings`, which is append-only:
-- rows are never deleted, and the only change ever allowed is setting
-- `removed_on` once, when a plant comes out of the ground. Every view of the
-- past is a query over this table; there is no separate versioning layer.

CREATE TABLE IF NOT EXISTS gardens (
    id         INTEGER PRIMARY KEY,
    name       TEXT    NOT NULL,
    width_in   INTEGER NOT NULL DEFAULT 360,   -- 30 ft
    height_in  INTEGER NOT NULL DEFAULT 240    -- 20 ft
);

-- Reference catalog, seeded from data/plants.json.
-- `family` (botanical) is what the rotation check keys on.
CREATE TABLE IF NOT EXISTS plants (
    id            INTEGER PRIMARY KEY,
    name          TEXT NOT NULL UNIQUE,
    family        TEXT NOT NULL,
    family_label  TEXT NOT NULL
);

-- Positions and sizes are in inches. Sizes are whole feet; each square foot
-- is one planting square.
CREATE TABLE IF NOT EXISTS beds (
    id         INTEGER PRIMARY KEY,
    garden_id  INTEGER NOT NULL REFERENCES gardens(id),
    name       TEXT    NOT NULL,
    x_in       INTEGER NOT NULL,
    y_in       INTEGER NOT NULL,
    width_in   INTEGER NOT NULL CHECK (width_in  > 0 AND width_in  % 12 = 0),
    height_in  INTEGER NOT NULL CHECK (height_in > 0 AND height_in % 12 = 0)
);

-- MVP decision: squares are addressed by (bed, row, col) directly rather than
-- through a separate cells table.
CREATE TABLE IF NOT EXISTS plantings (
    id          INTEGER PRIMARY KEY,
    bed_id      INTEGER NOT NULL REFERENCES beds(id),
    cell_row    INTEGER NOT NULL CHECK (cell_row >= 0),
    cell_col    INTEGER NOT NULL CHECK (cell_col >= 0),
    plant_id    INTEGER NOT NULL REFERENCES plants(id),
    planted_on  TEXT    NOT NULL,            -- ISO date
    removed_on  TEXT,                        -- ISO date; NULL while in the ground
    notes       TEXT,
    CHECK (removed_on IS NULL OR removed_on >= planted_on)
);

CREATE INDEX IF NOT EXISTS idx_plantings_square
    ON plantings (bed_id, cell_row, cell_col);

-- Append-only, enforced by the database rather than by convention.
CREATE TRIGGER IF NOT EXISTS plantings_never_delete
BEFORE DELETE ON plantings
BEGIN
    SELECT RAISE(ABORT, 'plantings are append-only');
END;

CREATE TRIGGER IF NOT EXISTS plantings_only_close_once
BEFORE UPDATE ON plantings
WHEN OLD.removed_on IS NOT NULL
  OR NEW.bed_id     IS NOT OLD.bed_id
  OR NEW.cell_row   IS NOT OLD.cell_row
  OR NEW.cell_col   IS NOT OLD.cell_col
  OR NEW.plant_id   IS NOT OLD.plant_id
  OR NEW.planted_on IS NOT OLD.planted_on
BEGIN
    SELECT RAISE(ABORT, 'plantings are append-only: only removed_on may be set, once');
END;

-- The sketch for next season. Unlike plantings, this is a scratch pad: a
-- square's plan can be changed or cleared freely, because nothing here has
-- happened yet. Planting the sketch copies it into `plantings` (where it
-- becomes permanent) and empties this table.
CREATE TABLE IF NOT EXISTS planned_plantings (
    id        INTEGER PRIMARY KEY,
    bed_id    INTEGER NOT NULL REFERENCES beds(id),
    cell_row  INTEGER NOT NULL CHECK (cell_row >= 0),
    cell_col  INTEGER NOT NULL CHECK (cell_col >= 0),
    plant_id  INTEGER NOT NULL REFERENCES plants(id),
    UNIQUE (bed_id, cell_row, cell_col)
);
