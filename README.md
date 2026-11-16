# Git Garden

A garden planner that remembers what grew where, and warns you before you
put the same plant family back in a bed too soon.

Lay out your beds, plant into one-foot squares, and pull plants when they
come out. Nothing is ever erased, so you can move the date back to any day
and see the garden as it was, or click a square to see everything that has
grown there. When you plant something, Git Garden checks the bed's last two
seasons and flags a crop rotation problem before it happens.

## Run it

Requires Go 1.22 or newer and Node.js 18 or newer. No C compiler needed.

```bash
cd web && npm install && npm run build && cd ..   # build the React frontend
go mod tidy                      # first time only: fetches the SQLite driver
go run . -seed-demo              # example garden with three seasons of history
```

Rebuild the frontend (`npm run build` in `web/`) after changing it, since the
Go server embeds the built files. While working on the UI, run the Go server
and `npm run dev` in `web/` side by side, then open the address Vite prints
(http://localhost:5173). It reloads as you edit and forwards `/api` calls to
the Go server.

Then open http://127.0.0.1:5000. After the first run, plain `go run .` keeps
your data. `go run . -reset -seed-demo` starts the demo over.

To see a warning with the demo data: open **Side yard**, pick **Tomato**, and
click an empty square. Tomatoes grew there last season. Try the same thing in
**Herb box** and it plants without a warning.

`go build` produces a single binary with the frontend embedded in it.

## Tests

```bash
go test ./...
```

## How it works

The interface never mentions version control, but the design borrows from it.

| Git idea | In Git Garden |
| --- | --- |
| Commit history | Every planting is recorded as you place it; there's no save button |
| `git blame` | Click a square to see everything that has grown there |
| `git checkout <date>` | Change the date in the header to see the garden on any day |
| Immutable history | Plants are pulled, never deleted |

All of it rests on one table. `plantings` is **append-only**: rows are never
deleted, and the only change allowed is setting `removed_on` once. SQLite
triggers enforce this (see `internal/db/schema.sql`), so the rule holds even
if the API has a bug.

Every view of the garden over time is then one predicate with a different
date:

```sql
planted_on <= :on AND (removed_on IS NULL OR removed_on > :on)
```

The rotation check (`internal/api/rotation.go`) looks for any plant from the
same botanical family in the same bed during the previous two years, which
is a three-year rotation.

## Layout

```
main.go                       flags, startup, serves the API and the embedded frontend
internal/db/                  opens SQLite, runs schema.sql, loads plants.json
internal/api/server.go        routes, error handling, plant catalog
internal/api/request.go       reading JSON bodies, dates, path values
internal/api/garden.go        garden and beds
internal/api/plantings.go     planting, pulling, history, point-in-time query
internal/api/rotation.go      crop rotation check
internal/api/demo.go          example garden
web/                          the UI: a React app built with Vite
web/src/App.jsx               top-level state: the date, the garden, what's planted
web/src/components/           yard map, draggable beds, bed grid, plant palette,
                              square history, rotation warning, toasts
web/src/lib/                  API client and shared helpers
```

Dependencies: the standard library (including its router) and
`modernc.org/sqlite`, a pure-Go SQLite driver. The frontend uses React and
draws the yard and beds as SVG.

## MVP decisions

- **One garden**, 30 × 20 ft. Beds are rectangles sized in whole feet.
- **Squares are addressed directly** by bed, row and column on each planting
  rather than through a separate cells table.
- **Resizing a bed is refused** if it would cut off a plant that's still
  growing, since plantings can't be deleted.
- **Backfilling past seasons** works as long as each square's history goes in
  date order. A square holds one planting at a time.

## Not in the MVP

Accounts and multiple gardens, overlapping-bed prevention, draft plans for
next season, comparing two seasons side by side, drag-and-drop from the plant
list, and undo.
