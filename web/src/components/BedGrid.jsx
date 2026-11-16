import { useEffect, useState } from "react";
import { familyColor, FOOT, squareLabel } from "../lib/garden.js";

// `sketched` is null in the garden; while planning, it maps squares to what's
// planned for them.
export default function BedGrid({
  bed, occupants, sketched, squareKey, selectedSquare, placing, onSquare, onBack, onRename,
}) {
  const { width_in: w, height_in: h, rows, cols } = bed;
  const range = (n) => Array.from({ length: n }, (_, i) => i);

  return (
    <>
      <div className="bed-header">
        <button type="button" className="quiet" onClick={onBack}>Back to yard</button>
        <BedName name={bed.name} onRename={onRename} />
        <span className="size">{cols} × {rows} ft</span>
      </div>

      <svg
        className={`bed-grid${placing ? " placing" : ""}`}
        viewBox={`-9 -9 ${w + 12} ${h + 12}`}
        role="group"
        aria-label={`${bed.name} planting squares`}
      >
        <rect className="frame" x={-2.5} y={-2.5} width={w + 5} height={h + 5} rx={1.2} />
        <rect className="soil" x={0} y={0} width={w} height={h} />

        {range(cols).map((c) => (
          <text key={`c${c}`} className="axis" x={c * FOOT + FOOT / 2} y={-4.5} textAnchor="middle">
            {c + 1}
          </text>
        ))}
        {range(rows).map((r) => (
          <text key={`r${r}`} className="axis" x={-5.5} y={r * FOOT + FOOT / 2 + 1.2} textAnchor="middle">
            {String.fromCharCode(65 + r)}
          </text>
        ))}

        {range(rows).flatMap((r) => range(cols).map((c) => (
          <Square
            key={squareKey(r, c)}
            row={r}
            col={c}
            occupant={occupants.get(squareKey(r, c))}
            planning={sketched != null}
            planned={sketched?.get(squareKey(r, c))}
            selected={selectedSquare?.row === r && selectedSquare?.col === c}
            onActivate={() => onSquare(r, c)}
          />
        )))}
      </svg>
    </>
  );
}

// The bed's name, editable in place. Saves on Enter or when focus leaves.
function BedName({ name, onRename }) {
  const [draft, setDraft] = useState(name);
  useEffect(() => setDraft(name), [name]);

  async function commit() {
    if (draft === name) return;
    if (!(await onRename(draft))) setDraft(name);
  }

  return (
    <input
      className="bed-title"
      aria-label="Bed name"
      maxLength={40}
      value={draft}
      onChange={(e) => setDraft(e.target.value)}
      onKeyDown={(e) => { if (e.key === "Enter") e.currentTarget.blur(); }}
      onBlur={commit}
    />
  );
}

// While planning, a sketched plant is drawn with a dashed outline and takes
// the square's place; what's growing in unsketched squares fades back.
function Square({ row, col, occupant, planning, planned, selected, onActivate }) {
  const label = squareLabel(row, col);
  let description = occupant ? occupant.plant_name : "empty";
  if (planning) {
    description = planned
      ? `${planned.plant_name} planned${occupant ? `, ${occupant.plant_name} growing now` : ""}`
      : `nothing planned${occupant ? `, ${occupant.plant_name} growing now` : ""}`;
  }
  const filled = planning ? planned : occupant;

  return (
    <g
      className={`cell${filled ? " filled" : ""}${selected ? " selected" : ""}`}
      transform={`translate(${col * FOOT} ${row * FOOT})`}
      tabIndex={0}
      role="button"
      aria-label={`Square ${label}, ${description}`}
      onClick={onActivate}
      onKeyDown={(e) => {
        if (e.key === "Enter" || e.key === " ") { e.preventDefault(); onActivate(); }
      }}
    >
      <rect className="square" x={0.5} y={0.5} width={FOOT - 1} height={FOOT - 1} rx={0.7} />
      {planned ? (
        <PlantMarker plant={planned} variant="planned" />
      ) : (
        occupant && <PlantMarker plant={occupant} variant={planning ? "faded" : undefined} />
      )}
    </g>
  );
}

function PlantMarker({ plant, variant }) {
  // Long names ("Brussels sprouts") wrap onto two lines rather than shrink.
  const name = plant.plant_name;
  const space = name.indexOf(" ");
  const lines = name.length > 9 && space > 0 ? [name.slice(0, space), name.slice(space + 1)] : [name];
  const twoLines = lines.length === 2;
  const fontSize = Math.min(twoLines ? 1.8 : 2.1, 19 / Math.max(...lines.map((l) => l.length)));

  return (
    <g className={`marker${variant ? ` ${variant}` : ""}`}>
      <circle
        cx={FOOT / 2}
        cy={twoLines ? 4.2 : 5}
        r={twoLines ? 2.8 : 3.2}
        fill={familyColor(plant.family)}
      />
      <text className="plant-name" x={FOOT / 2} textAnchor="middle" fontSize={fontSize}>
        {lines.map((line, i) => (
          <tspan key={i} x={FOOT / 2} y={twoLines ? 9.3 + i * 1.75 : 10.4}>{line}</tspan>
        ))}
      </text>
    </g>
  );
}
