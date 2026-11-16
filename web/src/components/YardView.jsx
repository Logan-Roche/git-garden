import { useRef, useState } from "react";
import { api } from "../lib/api.js";
import { FOOT, todayISO } from "../lib/garden.js";
import BedShape from "./BedShape.jsx";
import { useToast } from "./Toast.jsx";

const DEFAULT_BED = { width_in: 8 * FOOT, height_in: 4 * FOOT };

function overlaps(a, b, gap = FOOT) {
  return a.x_in < b.x_in + b.width_in + gap && b.x_in < a.x_in + a.width_in + gap
      && a.y_in < b.y_in + b.height_in + gap && b.y_in < a.y_in + a.height_in + gap;
}

// The first spot, scanning row by row, where a default bed fits with a foot of path around it.
function openSpot(garden) {
  const { width_in, height_in } = DEFAULT_BED;
  for (let y = FOOT; y + height_in <= garden.height_in; y += FOOT) {
    for (let x = FOOT; x + width_in <= garden.width_in; x += FOOT) {
      const candidate = { x_in: x, y_in: y, width_in, height_in };
      if (!garden.beds.some((b) => overlaps(candidate, b))) return candidate;
    }
  }
  return null;
}

const plural = (n, word) => `${n} ${word}${n === 1 ? "" : "s"}`;

// The dots drawn in one bed. While planning, sketched squares stand out and
// whatever is growing elsewhere fades back.
function marksFor(bedId, plantings, plan, planning) {
  const growing = plantings
    .filter((p) => p.bed_id === bedId)
    .map((p) => ({ key: `p${p.id}`, row: p.cell_row, col: p.cell_col, family: p.family }));
  if (!planning) return growing;

  const planned = plan
    .filter((i) => i.bed_id === bedId)
    .map((i) => ({ key: `i${i.id}`, row: i.cell_row, col: i.cell_col, family: i.family, variant: "planned" }));
  const sketched = new Set(planned.map((m) => `${m.row}:${m.col}`));
  return [
    ...growing.filter((m) => !sketched.has(`${m.row}:${m.col}`)).map((m) => ({ ...m, variant: "faded" })),
    ...planned,
  ];
}

export default function YardView({
  garden, plantings, plan, planning, reload, onOpenBed, onCompare, onPlanted,
}) {
  const toast = useToast();

  async function addBed() {
    const spot = openSpot(garden);
    if (!spot) {
      toast("There's no open space for another 8 × 4 ft bed. Move or shrink a bed first.", "error");
      return;
    }
    try {
      const bed = await api.createBed(spot);
      await reload();
      toast(`Added ${bed.name}.`);
    } catch (err) {
      toast(err.message, "error");
    }
  }

  const plannedIn = (bedId) => plan.filter((i) => i.bed_id === bedId).length;

  return (
    <>
      <aside className="sidebar">
        <h2>{planning ? "Next season" : "Your beds"}</h2>
        <p className="hint">
          {planning
            ? "Click a bed to sketch what goes where. Nothing is recorded until you plant it."
            : "Drag a bed to move it, or drag its corner to resize. Click a bed to plant in it."}
        </p>
        <button type="button" className="primary" onClick={addBed}>Add a bed</button>
        <ul className="bed-list">
          {garden.beds.map((bed) => (
            <li key={bed.id}>
              <button type="button" onClick={() => onOpenBed(bed.id)}>
                <span>{bed.name}</span>
                <span className="size">
                  {planning ? `${plannedIn(bed.id)} planned` : `${bed.cols} × ${bed.rows} ft`}
                </span>
              </button>
            </li>
          ))}
        </ul>
        {planning ? (
          <PlanPanel plan={plan} reload={reload} onPlanted={onPlanted} />
        ) : (
          <button type="button" className="quiet sidebar-action" onClick={onCompare}>
            Compare two seasons
          </button>
        )}
      </aside>

      <section className="stage">
        <YardMap
          garden={garden}
          marksFor={(bedId) => marksFor(bedId, plantings, plan, planning)}
          reload={reload}
          onOpenBed={onOpenBed}
        />
        {garden.beds.length === 0 && (
          <p className="empty-note">Add your first bed to start planning.</p>
        )}
      </section>
    </>
  );
}

// Puts the whole sketch in the ground at once, or throws it away.
function PlanPanel({ plan, reload, onPlanted }) {
  const toast = useToast();
  const [plantedOn, setPlantedOn] = useState(todayISO);
  const [busy, setBusy] = useState(false);

  if (plan.length === 0) {
    return (
      <div className="plan-panel">
        <p className="hint">
          Nothing sketched yet. Open a bed, pick a plant, and click the squares where it should go.
        </p>
      </div>
    );
  }

  async function plantIt() {
    setBusy(true);
    try {
      const r = await api.plantPlan(plantedOn);
      const parts = [`Planted ${plural(r.planted, "square")}`];
      if (r.pulled) parts.push(`pulled ${plural(r.pulled, "plant")} to make room`);
      if (r.kept) parts.push(`${r.kept} already growing`);
      toast(`${parts.join(", ")}.`);
      await reload();
      onPlanted(plantedOn);
    } catch (err) {
      toast(err.message, "error");
    } finally {
      setBusy(false);
    }
  }

  async function clearIt() {
    if (!window.confirm(`Clear all ${plural(plan.length, "sketched square")}?`)) return;
    try {
      await api.clearPlan();
      await reload();
      toast("Cleared the sketch.");
    } catch (err) {
      toast(err.message, "error");
    }
  }

  return (
    <div className="plan-panel">
      <h3>Ready to plant?</h3>
      <p className="hint">
        {plural(plan.length, "square")} sketched. Once they're in the ground, record them all at
        once. Anything growing in those squares comes out that day.
      </p>
      <label htmlFor="planted-on">Planted on</label>
      <input
        id="planted-on"
        type="date"
        required
        value={plantedOn}
        onChange={(e) => e.target.value && setPlantedOn(e.target.value)}
      />
      <button type="button" className="primary" disabled={busy} onClick={plantIt}>
        We planted it
      </button>
      <button type="button" className="quiet" disabled={busy} onClick={clearIt}>
        Clear the sketch
      </button>
    </div>
  );
}

function YardMap({ garden, marksFor, reload, onOpenBed }) {
  const svgRef = useRef(null);
  const { width_in: w, height_in: h } = garden;

  // One-foot grid on the lawn.
  const xs = [];
  for (let x = 0; x <= w; x += FOOT) xs.push(x);
  const ys = [];
  for (let y = 0; y <= h; y += FOOT) ys.push(y);

  return (
    <svg
      ref={svgRef}
      className="yard"
      viewBox={`-4 -10 ${w + 8} ${h + 14}`}
      role="group"
      aria-label={`${garden.name}, ${w / FOOT} by ${h / FOOT} feet`}
    >
      {xs.map((x) => <line key={`x${x}`} className="grid-line" x1={x} y1={0} x2={x} y2={h} />)}
      {ys.map((y) => <line key={`y${y}`} className="grid-line" x1={0} y1={y} x2={w} y2={y} />)}
      {garden.beds.map((bed) => (
        <BedShape
          key={bed.id}
          svgRef={svgRef}
          garden={garden}
          bed={bed}
          marks={marksFor(bed.id)}
          reload={reload}
          onOpen={() => onOpenBed(bed.id)}
        />
      ))}
    </svg>
  );
}
