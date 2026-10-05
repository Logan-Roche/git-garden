import { api } from "./api.js";
import { el, familyColor, svgEl, svgPoint, toast } from "./ui.js";

const FOOT = 12;
const MOVE_SNAP = 6;
const DEFAULT_BED = { width_in: 8 * FOOT, height_in: 4 * FOOT };

const snap = (value, step) => Math.round(value / step) * step;
const clamp = (value, lo, hi) => Math.min(Math.max(value, lo), hi);
const feet = (inches) => inches / FOOT;

export function renderYard(state, actions) {
  renderSidebar(state, actions);
  renderStage(state, actions);
  document.getElementById("details").hidden = true;
  document.querySelector(".layout").classList.remove("with-details");
}

function renderSidebar(state, actions) {
  const sidebar = document.getElementById("sidebar");
  const beds = state.garden.beds;

  sidebar.replaceChildren(
    el("h2", {}, ["Your beds"]),
    el("p", { class: "hint" }, [
      "Drag a bed to move it, or drag its corner to resize. Click a bed to plant in it.",
    ]),
    el("button", { class: "primary", type: "button", onclick: () => addBed(state, actions) }, [
      "Add a bed",
    ]),
    el("ul", { class: "bed-list" }, beds.map((bed) =>
      el("li", {}, [
        el("button", { type: "button", onclick: () => actions.openBed(bed.id) }, [
          el("span", {}, [bed.name]),
          el("span", { class: "size" }, [`${bed.cols} × ${bed.rows} ft`]),
        ]),
      ])
    )),
  );
}

function renderStage(state, actions) {
  const stage = document.getElementById("stage");
  const { garden } = state;

  const svg = svgEl("svg", {
    class: "yard",
    viewBox: `-4 -10 ${garden.width_in + 8} ${garden.height_in + 14}`,
    role: "group",
    "aria-label": `${garden.name}, ${feet(garden.width_in)} by ${feet(garden.height_in)} feet`,
  });

  // One-foot grid on the lawn.
  for (let x = 0; x <= garden.width_in; x += FOOT) {
    svg.append(svgEl("line", { class: "grid-line", x1: x, y1: 0, x2: x, y2: garden.height_in }));
  }
  for (let y = 0; y <= garden.height_in; y += FOOT) {
    svg.append(svgEl("line", { class: "grid-line", x1: 0, y1: y, x2: garden.width_in, y2: y }));
  }

  for (const bed of garden.beds) {
    svg.append(bedGroup(svg, bed, state, actions));
  }

  stage.replaceChildren(svg);
  if (garden.beds.length === 0) {
    stage.append(el("p", { class: "empty-note" }, ["Add your first bed to start planning."]));
  }
}

function drawBed(group, bed, plantings) {
  const { width_in: w, height_in: h } = bed;
  const labelY = bed.y_in < 8 ? h + 6 : -2.5;

  group.replaceChildren(
    svgEl("rect", { class: "frame", width: w, height: h, rx: 1.5 }),
    svgEl("rect", { class: "soil", x: 2, y: 2, width: w - 4, height: h - 4, rx: 0.5 }),
    ...plantings
      .filter((p) => p.bed_id === bed.id && p.cell_row < bed.rows && p.cell_col < bed.cols)
      .map((p) => svgEl("circle", {
        class: "plant-dot",
        cx: p.cell_col * FOOT + FOOT / 2,
        cy: p.cell_row * FOOT + FOOT / 2,
        r: 3.4,
        fill: familyColor(p.family),
      })),
    Object.assign(svgEl("text", { class: "bed-name", x: 0, y: labelY }), { textContent: bed.name }),
    svgEl("rect", { class: "handle", x: w - 5, y: h - 5, width: 7, height: 7, rx: 1 }),
  );
  group.setAttribute("transform", `translate(${bed.x_in} ${bed.y_in})`);
}

function bedGroup(svg, bed, state, actions) {
  const { garden } = state;
  const group = svgEl("g", {
    class: "bed",
    tabindex: 0,
    role: "button",
    "aria-label": `${bed.name}, ${bed.cols} by ${bed.rows} feet. Press Enter to plant, arrow keys to move.`,
  });
  drawBed(group, bed, state.plantings);

  let drag = null;

  group.addEventListener("pointerdown", (event) => {
    if (event.button !== 0) return;
    const resizing = event.target.classList.contains("handle");
    drag = {
      resizing,
      start: svgPoint(svg, event),
      orig: { ...bed },
      next: { ...bed },
      changed: false,
    };
    group.setPointerCapture(event.pointerId);
    group.classList.add("dragging");
    event.preventDefault();
  });

  group.addEventListener("pointermove", (event) => {
    if (!drag) return;
    const pt = svgPoint(svg, event);
    const dx = pt.x - drag.start.x;
    const dy = pt.y - drag.start.y;
    const o = drag.orig;

    if (drag.resizing) {
      drag.next.width_in = clamp(snap(o.width_in + dx, FOOT), FOOT, garden.width_in - o.x_in);
      drag.next.height_in = clamp(snap(o.height_in + dy, FOOT), FOOT, garden.height_in - o.y_in);
    } else {
      drag.next.x_in = clamp(snap(o.x_in + dx, MOVE_SNAP), 0, garden.width_in - o.width_in);
      drag.next.y_in = clamp(snap(o.y_in + dy, MOVE_SNAP), 0, garden.height_in - o.height_in);
    }
    drag.next.cols = drag.next.width_in / FOOT;
    drag.next.rows = drag.next.height_in / FOOT;
    drag.changed = ["x_in", "y_in", "width_in", "height_in"].some((k) => drag.next[k] !== o[k]);
    drawBed(group, drag.next, state.plantings);
  });

  const finish = async () => {
    if (!drag) return;
    const { changed, next, orig, resizing } = drag;
    drag = null;
    group.classList.remove("dragging");

    if (!changed) {
      if (!resizing) actions.openBed(bed.id);
      return;
    }
    const body = resizing
      ? { width_in: next.width_in, height_in: next.height_in }
      : { x_in: next.x_in, y_in: next.y_in };
    try {
      await api.updateBed(bed.id, body);
      await actions.reload();
    } catch (err) {
      drawBed(group, orig, state.plantings);
      toast(err.message, "error");
    }
  };
  group.addEventListener("pointerup", finish);
  group.addEventListener("pointercancel", finish);

  group.addEventListener("keydown", async (event) => {
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      actions.openBed(bed.id);
      return;
    }
    const step = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] }[event.key];
    if (!step) return;
    event.preventDefault();
    const x_in = clamp(bed.x_in + step[0] * MOVE_SNAP, 0, garden.width_in - bed.width_in);
    const y_in = clamp(bed.y_in + step[1] * MOVE_SNAP, 0, garden.height_in - bed.height_in);
    try {
      await api.updateBed(bed.id, { x_in, y_in });
      await actions.reload({ focusBed: bed.id });
    } catch (err) {
      toast(err.message, "error");
    }
  });

  group.dataset.bedId = bed.id;
  return group;
}

function overlaps(a, b, gap = FOOT) {
  return a.x_in < b.x_in + b.width_in + gap && b.x_in < a.x_in + a.width_in + gap
      && a.y_in < b.y_in + b.height_in + gap && b.y_in < a.y_in + a.height_in + gap;
}

async function addBed(state, actions) {
  const { garden } = state;
  const { width_in, height_in } = DEFAULT_BED;
  let spot = null;
  outer: for (let y = FOOT; y + height_in <= garden.height_in; y += FOOT) {
    for (let x = FOOT; x + width_in <= garden.width_in; x += FOOT) {
      const candidate = { x_in: x, y_in: y, width_in, height_in };
      if (!garden.beds.some((b) => overlaps(candidate, b))) { spot = candidate; break outer; }
    }
  }
  if (!spot) {
    toast("There's no open space for another 8 × 4 ft bed. Move or shrink a bed first.", "error");
    return;
  }
  try {
    const bed = await api.createBed(spot);
    await actions.reload();
    toast(`Added ${bed.name}.`);
  } catch (err) {
    toast(err.message, "error");
  }
}
