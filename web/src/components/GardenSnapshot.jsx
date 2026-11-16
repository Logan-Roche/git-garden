import { familyColor, FOOT } from "../lib/garden.js";

// A read-only drawing of the whole garden: beds, what's in each square, and
// an outline around any square listed in `highlight` ("bedId:row:col").
export default function GardenSnapshot({ garden, plantings, highlight, label }) {
  const { width_in: w, height_in: h } = garden;

  return (
    <svg className="yard snapshot" viewBox={`-4 -10 ${w + 8} ${h + 14}`} role="img" aria-label={label}>
      {garden.beds.map((bed) => {
        const inBed = plantings.filter(
          (p) => p.bed_id === bed.id && p.cell_row < bed.rows && p.cell_col < bed.cols,
        );
        const marked = [];
        for (let r = 0; r < bed.rows; r++) {
          for (let c = 0; c < bed.cols; c++) {
            if (highlight.has(`${bed.id}:${r}:${c}`)) marked.push([r, c]);
          }
        }
        return (
          <g key={bed.id} transform={`translate(${bed.x_in} ${bed.y_in})`}>
            <rect className="frame" width={bed.width_in} height={bed.height_in} rx={1.5} />
            <rect className="soil" x={2} y={2} width={bed.width_in - 4} height={bed.height_in - 4} rx={0.5} />
            {marked.map(([r, c]) => (
              <rect
                key={`${r}:${c}`}
                className="changed-square"
                x={c * FOOT + 1}
                y={r * FOOT + 1}
                width={FOOT - 2}
                height={FOOT - 2}
                rx={1}
              />
            ))}
            {inBed.map((p) => (
              <circle
                key={p.id}
                className="plant-dot"
                cx={p.cell_col * FOOT + FOOT / 2}
                cy={p.cell_row * FOOT + FOOT / 2}
                r={3.4}
                fill={familyColor(p.family)}
              />
            ))}
            <text className="bed-name" x={0} y={bed.y_in < 8 ? bed.height_in + 6 : -2.5}>
              {bed.name}
            </text>
          </g>
        );
      })}
    </svg>
  );
}
