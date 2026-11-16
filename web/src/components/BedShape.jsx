import { useRef, useState } from "react";
import { api } from "../lib/api.js";
import { familyColor, FOOT, svgPoint } from "../lib/garden.js";
import { useToast } from "./Toast.jsx";

const MOVE_SNAP = 6; // beds move in half-foot steps

const snap = (value, step) => Math.round(value / step) * step;
const clamp = (value, lo, hi) => Math.min(Math.max(value, lo), hi);

// One bed on the yard map. While it's being dragged, `preview` holds where it
// would land; the change is only sent to the server when the pointer lets go.
// `marks` are the dots to draw: { key, row, col, family, variant? }.
export default function BedShape({ svgRef, garden, bed, marks, reload, onOpen }) {
  const toast = useToast();
  const drag = useRef(null);
  const [preview, setPreview] = useState(null);
  const [dragging, setDragging] = useState(false);

  const shown = preview ?? bed;
  const { width_in: w, height_in: h } = shown;
  const labelY = shown.y_in < 8 ? h + 6 : -2.5;
  const dots = marks.filter((m) => m.row < shown.rows && m.col < shown.cols);

  async function save(body) {
    try {
      await api.updateBed(bed.id, body);
      await reload();
    } catch (err) {
      toast(err.message, "error");
    } finally {
      setPreview(null);
    }
  }

  function onPointerDown(event) {
    if (event.button !== 0) return;
    drag.current = {
      resizing: event.target.classList.contains("handle"),
      start: svgPoint(svgRef.current, event),
      next: bed,
      changed: false,
    };
    event.currentTarget.setPointerCapture(event.pointerId);
    setDragging(true);
    event.preventDefault();
  }

  function onPointerMove(event) {
    const d = drag.current;
    if (!d) return;
    const pt = svgPoint(svgRef.current, event);
    const dx = pt.x - d.start.x;
    const dy = pt.y - d.start.y;
    const next = { ...bed };

    if (d.resizing) {
      next.width_in = clamp(snap(bed.width_in + dx, FOOT), FOOT, garden.width_in - bed.x_in);
      next.height_in = clamp(snap(bed.height_in + dy, FOOT), FOOT, garden.height_in - bed.y_in);
    } else {
      next.x_in = clamp(snap(bed.x_in + dx, MOVE_SNAP), 0, garden.width_in - bed.width_in);
      next.y_in = clamp(snap(bed.y_in + dy, MOVE_SNAP), 0, garden.height_in - bed.height_in);
    }
    next.cols = next.width_in / FOOT;
    next.rows = next.height_in / FOOT;
    d.next = next;
    d.changed = ["x_in", "y_in", "width_in", "height_in"].some((k) => next[k] !== bed[k]);
    setPreview(next);
  }

  function finish() {
    const d = drag.current;
    if (!d) return;
    drag.current = null;
    setDragging(false);

    if (!d.changed) {
      setPreview(null);
      if (!d.resizing) onOpen();
      return;
    }
    save(d.resizing
      ? { width_in: d.next.width_in, height_in: d.next.height_in }
      : { x_in: d.next.x_in, y_in: d.next.y_in });
  }

  function onKeyDown(event) {
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      onOpen();
      return;
    }
    const step = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] }[event.key];
    if (!step) return;
    event.preventDefault();
    save({
      x_in: clamp(bed.x_in + step[0] * MOVE_SNAP, 0, garden.width_in - bed.width_in),
      y_in: clamp(bed.y_in + step[1] * MOVE_SNAP, 0, garden.height_in - bed.height_in),
    });
  }

  return (
    <g
      className={`bed${dragging ? " dragging" : ""}`}
      transform={`translate(${shown.x_in} ${shown.y_in})`}
      tabIndex={0}
      role="button"
      aria-label={`${bed.name}, ${bed.cols} by ${bed.rows} feet. Press Enter to plant, arrow keys to move.`}
      onPointerDown={onPointerDown}
      onPointerMove={onPointerMove}
      onPointerUp={finish}
      onPointerCancel={finish}
      onKeyDown={onKeyDown}
    >
      <rect className="frame" width={w} height={h} rx={1.5} />
      <rect className="soil" x={2} y={2} width={w - 4} height={h - 4} rx={0.5} />
      {dots.map((m) => (
        <circle
          key={m.key}
          className={`plant-dot${m.variant ? ` ${m.variant}` : ""}`}
          cx={m.col * FOOT + FOOT / 2}
          cy={m.row * FOOT + FOOT / 2}
          r={3.4}
          fill={familyColor(m.family)}
        />
      ))}
      <text className="bed-name" x={0} y={labelY}>{bed.name}</text>
      <rect className="handle" x={w - 5} y={h - 5} width={7} height={7} rx={1} />
    </g>
  );
}
