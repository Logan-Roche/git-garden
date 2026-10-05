import { api } from "./api.js";
import { el, familyColor, formatDate, squareLabel, svgEl, toast } from "./ui.js";

const FOOT = 12;
const capitalize = (s) => s.charAt(0).toUpperCase() + s.slice(1);
const swatch = (family) =>
  el("span", { class: "swatch", style: `background:${familyColor(family)}`, "aria-hidden": "true" });

const occupantAt = (state, bedId, row, col) =>
  state.plantings.find((p) => p.bed_id === bedId && p.cell_row === row && p.cell_col === col);

export function renderBed(state, actions) {
  const bed = state.garden.beds.find((b) => b.id === state.bedId);
  document.querySelector(".layout").classList.add("with-details");

  const sidebar = document.getElementById("sidebar");
  if (sidebar.dataset.view !== "palette") renderPalette(state);
  renderGrid(state, actions, bed);
  renderDetails(state, actions, bed);
}

// Plant palette ---------------------------------------------------------

function paletteHint(state) {
  const plant = state.plants.find((p) => p.id === state.selectedPlantId);
  return plant
    ? `Click an empty square to plant ${plant.name}. Press Esc when you're done.`
    : "Pick a plant, then click empty squares to plant it on the date shown above.";
}

export function selectPlant(state, plantId) {
  state.selectedPlantId = plantId;
  for (const chip of document.querySelectorAll(".chip")) {
    chip.setAttribute("aria-pressed", String(Number(chip.dataset.plantId) === plantId));
  }
  const hint = document.getElementById("palette-hint");
  if (hint) hint.textContent = paletteHint(state);
  document.querySelector(".bed-grid")?.classList.toggle("placing", plantId != null);
}

function renderPalette(state) {
  const sidebar = document.getElementById("sidebar");
  sidebar.dataset.view = "palette";

  const groups = new Map();
  for (const p of state.plants) {
    if (!groups.has(p.family)) groups.set(p.family, { label: p.family_label, plants: [] });
    groups.get(p.family).plants.push(p);
  }

  sidebar.replaceChildren(
    el("h2", {}, ["Plants"]),
    el("p", { class: "hint", id: "palette-hint" }, [paletteHint(state)]),
    ...[...groups].map(([family, group]) =>
      el("section", { class: "family" }, [
        el("h3", {}, [swatch(family), capitalize(group.label)]),
        el("div", { class: "chips" }, group.plants.map((p) =>
          el("button", {
            type: "button",
            class: "chip",
            "data-plant-id": p.id,
            "aria-pressed": String(p.id === state.selectedPlantId),
            style: `--chip:${familyColor(family)}`,
            onclick: () => selectPlant(state, state.selectedPlantId === p.id ? null : p.id),
          }, [p.name])
        )),
      ])
    ),
  );
}

// Planting grid ---------------------------------------------------------

function renderGrid(state, actions, bed) {
  const stage = document.getElementById("stage");
  const { width_in: w, height_in: h } = bed;

  const nameInput = el("input", {
    class: "bed-title", value: bed.name, "aria-label": "Bed name", maxlength: 40,
  });
  nameInput.addEventListener("keydown", (e) => { if (e.key === "Enter") nameInput.blur(); });
  nameInput.addEventListener("change", async () => {
    try {
      await api.updateBed(bed.id, { name: nameInput.value });
      await actions.reload();
    } catch (err) {
      nameInput.value = bed.name;
      toast(err.message, "error");
    }
  });

  const svg = svgEl("svg", {
    class: `bed-grid${state.selectedPlantId != null ? " placing" : ""}`,
    viewBox: `-9 -9 ${w + 12} ${h + 12}`,
    role: "group",
    "aria-label": `${bed.name} planting squares`,
  });

  svg.append(svgEl("rect", { class: "frame", x: -2.5, y: -2.5, width: w + 5, height: h + 5, rx: 1.2 }));
  svg.append(svgEl("rect", { class: "soil", x: 0, y: 0, width: w, height: h }));

  for (let c = 0; c < bed.cols; c++) {
    svg.append(Object.assign(
      svgEl("text", { class: "axis", x: c * FOOT + FOOT / 2, y: -4.5, "text-anchor": "middle" }),
      { textContent: String(c + 1) },
    ));
  }
  for (let r = 0; r < bed.rows; r++) {
    svg.append(Object.assign(
      svgEl("text", { class: "axis", x: -5.5, y: r * FOOT + FOOT / 2 + 1.2, "text-anchor": "middle" }),
      { textContent: String.fromCharCode(65 + r) },
    ));
  }

  for (let r = 0; r < bed.rows; r++) {
    for (let c = 0; c < bed.cols; c++) {
      svg.append(squareNode(state, actions, bed, r, c));
    }
  }

  stage.replaceChildren(
    el("div", { class: "bed-header" }, [
      el("button", { type: "button", class: "quiet", onclick: actions.backToYard }, ["Back to yard"]),
      nameInput,
      el("span", { class: "size" }, [`${bed.cols} × ${bed.rows} ft`]),
    ]),
    svg,
  );

  if (state.focusSquare) {
    state.focusSquare = false;
    svg.querySelector(".cell.selected")?.focus({ preventScroll: true });
  }
}

function squareNode(state, actions, bed, row, col) {
  const label = squareLabel(row, col);
  const occupant = occupantAt(state, bed.id, row, col);
  const selected = state.selectedSquare?.row === row && state.selectedSquare?.col === col;

  const group = svgEl("g", {
    class: `cell${occupant ? " filled" : ""}${selected ? " selected" : ""}`,
    transform: `translate(${col * FOOT} ${row * FOOT})`,
    tabindex: 0,
    role: "button",
    "aria-label": occupant ? `Square ${label}, ${occupant.plant_name}` : `Square ${label}, empty`,
  });
  group.append(svgEl("rect", { class: "square", x: 0.5, y: 0.5, width: FOOT - 1, height: FOOT - 1, rx: 0.7 }));

  if (occupant) {
    // Long names ("Brussels sprouts") wrap onto two lines rather than shrink.
    const name = occupant.plant_name;
    const lines = name.length > 9 && name.includes(" ")
      ? [name.slice(0, name.indexOf(" ")), name.slice(name.indexOf(" ") + 1)]
      : [name];
    const twoLines = lines.length === 2;
    group.append(svgEl("circle", {
      cx: FOOT / 2, cy: twoLines ? 4.2 : 5, r: twoLines ? 2.8 : 3.2, fill: familyColor(occupant.family),
    }));
    const text = svgEl("text", {
      class: "plant-name",
      x: FOOT / 2,
      "text-anchor": "middle",
      "font-size": Math.min(twoLines ? 1.8 : 2.1, 19 / Math.max(...lines.map((l) => l.length))),
    });
    lines.forEach((line, i) => {
      text.append(Object.assign(
        svgEl("tspan", { x: FOOT / 2, y: twoLines ? 9.3 + i * 1.75 : 10.4 }),
        { textContent: line },
      ));
    });
    group.append(text);
  }

  const activate = () => onSquare(state, actions, bed, row, col);
  group.addEventListener("click", activate);
  group.addEventListener("keydown", (e) => {
    if (e.key === "Enter" || e.key === " ") { e.preventDefault(); activate(); }
  });
  return group;
}

async function onSquare(state, actions, bed, row, col) {
  state.selectedSquare = { row, col };
  state.focusSquare = true;
  const occupant = occupantAt(state, bed.id, row, col);
  const plant = state.plants.find((p) => p.id === state.selectedPlantId);
  actions.render(); // show the newly selected square before any warning appears

  if (plant && !occupant) {
    await placePlant(state, bed, row, col, plant);
  } else if (plant && occupant) {
    toast(`Square ${squareLabel(row, col)} already has ${occupant.plant_name}. Pull it first.`);
  }
  await actions.reload();
}

async function placePlant(state, bed, row, col, plant) {
  try {
    const check = await api.rotationCheck(bed.id, plant.id, state.on);
    if (!check.ok && !(await confirmRotation(check))) return;
    await api.plant(bed.id, {
      plant_id: plant.id, cell_row: row, cell_col: col, planted_on: state.on,
    });
    toast(`Planted ${plant.name} in ${squareLabel(row, col)}.`);
  } catch (err) {
    toast(err.message, "error");
  }
}

function confirmRotation(check) {
  const dialog = document.getElementById("rotation-dialog");
  dialog.querySelector("#rotation-title").textContent =
    `This bed had the ${check.family_label} recently`;
  dialog.querySelector("#rotation-message").textContent = check.message;
  dialog.querySelector("#rotation-plant").textContent = `Plant ${check.plant} anyway`;
  dialog.returnValue = "";
  dialog.showModal();
  return new Promise((resolve) => {
    dialog.addEventListener("close", () => resolve(dialog.returnValue === "plant"), { once: true });
  });
}

// Square history --------------------------------------------------------

function renderDetails(state, actions, bed) {
  const details = document.getElementById("details");
  details.hidden = false;

  if (!state.selectedSquare) {
    details.replaceChildren(
      el("h2", {}, ["Square history"]),
      el("p", { class: "hint" }, ["Click any square to see everything that has grown there."]),
    );
    return;
  }

  const { row, col } = state.selectedSquare;
  const label = squareLabel(row, col);
  const occupant = occupantAt(state, bed.id, row, col);
  const history = state.history?.plantings ?? [];

  const children = [el("h2", {}, [`Square ${label}`])];

  if (occupant) {
    children.push(el("div", { class: "now" }, [
      el("p", { class: "now-plant" }, [swatch(occupant.family), occupant.plant_name]),
      el("p", { class: "hint" }, [`In the ground since ${formatDate(occupant.planted_on)}.`]),
      el("button", {
        type: "button",
        class: "quiet",
        onclick: async () => {
          try {
            await api.pull(occupant.id, state.on);
            toast(`Pulled ${occupant.plant_name} from ${label}.`);
          } catch (err) {
            toast(err.message, "error");
          }
          await actions.reload();
        },
      }, [`Pull it out on ${formatDate(state.on)}`]),
    ]));
  } else {
    children.push(el("p", { class: "hint" }, [`Empty on ${formatDate(state.on)}.`]));
  }

  children.push(el("h3", { class: "history-title" }, ["Everything grown here"]));
  if (history.length === 0) {
    children.push(el("p", { class: "hint" }, ["Nothing yet."]));
  } else {
    children.push(el("ol", { class: "history" }, history.map((p) =>
      el("li", {}, [
        swatch(p.family),
        el("div", {}, [
          el("strong", {}, [p.plant_name]),
          el("span", { class: "dates" }, [
            `${formatDate(p.planted_on)} – ${p.removed_on ? formatDate(p.removed_on) : "still growing"}`,
          ]),
        ]),
      ])
    )));
  }

  details.replaceChildren(...children);
}
