# Git Garden

A garden planner that remembers what grew where, and warns you before you
put the same plant family back in a bed too soon.

Lay out your beds, plant into one-foot squares, and pull plants when they
come out. Nothing is ever erased, so you can drag the season slider back to
any day and see the garden as it was, put two seasons side by side, or click
a square to see everything that has grown there. Sketch next spring before
it happens, then record the whole sketch in one go once it's in the ground.
Whenever you plant or plan something, Git Garden checks the bed's last two
seasons and flags a crop rotation problem before it happens.

## Run it

Requires Go 1.22 or newer and Node.js 18 or newer. No C compiler needed.

```bash
cd web && npm install && npm run build && cd ..   # build the React frontend
go mod tidy                      # first time only: fetches the SQLite driver
go run . -seed-demo              # example garden with three seasons of history
```

Then open http://127.0.0.1:5000. After the first run, plain `go run .` keeps
your data. `go run . -reset -seed-demo` starts the demo over.

`go build` produces a single binary with the frontend embedded in it.

Rebuild the frontend (`npm run build` in `web/`) after changing it, since the
Go server embeds the built files. While working on the UI, run the Go server
and `npm run dev` in `web/` side by side, then open the address Vite prints
(http://localhost:5173). It reloads as you edit and forwards `/api` calls to
the Go server.

### A tour of the demo

- **Rotation warning:** open **Side yard**, pick **Tomato**, and click an
  empty square. Tomatoes grew there last season. Try the same thing in
  **Herb box** and it plants without a warning.
- **Season slider:** drag the slider in the header, or click a year under
  it, and watch the beds fill and empty season by season.
- **Compare seasons:** click **Compare two seasons** under the bed list. The
  outlined squares are the ones that changed since the same day last year.
- **Next season:** switch the header to **Plan next season**. Tomatoes are
  sketched back into the back fence after three years away. Open a bed to
  change the sketch, then click **We planted it** to record it all at once.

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
| `git log` / `git checkout <date>` | The season slider redraws the garden on any day |
| `git diff` | Compare two seasons side by side |
| Branch, then merge | Sketch next spring, then "We planted it" |
| Immutable history | Plants are pulled, never deleted |

The history rests on one table. `plantings` is **append-only**: rows are
never deleted, and the only change allowed is setting `removed_on` once.
SQLite triggers enforce this (see `internal/db/schema.sql`), so the rule
holds even if the API has a bug.

Every view of the garden over time is then one predicate with a different
date:

```sql
planted_on <= :on AND (removed_on IS NULL OR removed_on > :on)
```

The garden today, the season slider, the comparison (the same query run for
two dates and lined up square by square) and the per-square history are all
this one query.

There are five tables: `gardens`, `plants`, `beds`, `plantings`, and
`planned_plantings`. The last one holds the sketch for next season. It's
the one table that can be freely edited, because nothing in it has happened
yet. Planting the sketch copies every square into `plantings` in a single
transaction, pulling whatever was growing there that day, and then empties
the sketch. If any square can't be planted, nothing changes.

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
internal/api/seasons.go       timeline for the season slider, comparing two days
internal/api/plan.go          sketching next season and planting the sketch
internal/api/demo.go          example garden
web/                          the UI: a React app built with Vite
web/src/App.jsx               top-level state: the date, garden or planning mode,
                              the garden, what's planted, the sketch
web/src/components/           yard map, draggable beds, bed grid, plant palette,
                              season slider, comparison, square history,
                              rotation warning, toasts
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
- **One sketch at a time**, for the next season. Planting it keeps a square
  that's already growing the planned plant (a perennial herb, say) instead of
  pulling and replanting it. Shrinking a bed drops sketched squares that no
  longer fit.

## Not in the MVP

Accounts and multiple gardens, overlapping-bed prevention, drag-and-drop from
the plant list, and undo.
