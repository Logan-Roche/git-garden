import { useRef } from "react";
import { api } from "../lib/api.js";
import { FOOT } from "../lib/garden.js";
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

export default function YardView({ garden, plantings, reload, onOpenBed, onCompare }) {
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

  return (
    <>
      <aside className="sidebar">
        <h2>Your beds</h2>
        <p className="hint">
          Drag a bed to move it, or drag its corner to resize. Click a bed to plant in it.
        </p>
        <button type="button" className="primary" onClick={addBed}>Add a bed</button>
        <ul className="bed-list">
          {garden.beds.map((bed) => (
            <li key={bed.id}>
              <button type="button" onClick={() => onOpenBed(bed.id)}>
                <span>{bed.name}</span>
                <span className="size">{bed.cols} × {bed.rows} ft</span>
              </button>
            </li>
          ))}
        </ul>
        <button type="button" className="quiet sidebar-action" onClick={onCompare}>
          Compare two seasons
        </button>
      </aside>

      <section className="stage">
        <YardMap garden={garden} plantings={plantings} reload={reload} onOpenBed={onOpenBed} />
        {garden.beds.length === 0 && (
          <p className="empty-note">Add your first bed to start planning.</p>
        )}
      </section>
    </>
  );
}

function YardMap({ garden, plantings, reload, onOpenBed }) {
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
          plantings={plantings}
          reload={reload}
          onOpen={() => onOpenBed(bed.id)}
        />
      ))}
    </svg>
  );
}
