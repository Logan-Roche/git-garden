import { api } from "./api.js";
import { renderBed, selectPlant } from "./bed.js";
import { todayISO, toast } from "./ui.js";
import { renderYard } from "./yard.js";

const state = {
  on: todayISO(),
  view: "yard",
  garden: null,
  plantings: [],   // everything in the ground on state.on
  plants: [],      // catalog
  bedId: null,
  selectedPlantId: null,
  selectedSquare: null,
  history: null,
  focusSquare: false,
};

const dateInput = document.getElementById("on-date");
dateInput.value = state.on;

async function load(opts = {}) {
  try {
    const [garden, plantings] = await Promise.all([api.garden(), api.plantings(state.on)]);
    state.garden = garden;
    state.plantings = plantings;

    if (state.view === "bed" && !garden.beds.some((b) => b.id === state.bedId)) {
      state.view = "yard";
    }
    if (state.view === "bed" && state.selectedSquare) {
      const { row, col } = state.selectedSquare;
      state.history = await api.history(state.bedId, row, col);
    }

    render();
    if (opts.focusBed) {
      document.querySelector(`.bed[data-bed-id="${opts.focusBed}"]`)?.focus();
    }
  } catch (err) {
    toast(err.message, "error");
  }
}

const actions = {
  reload: load,
  render: () => render(),
  openBed(id) {
    state.view = "bed";
    state.bedId = id;
    state.selectedSquare = null;
    state.history = null;
    render();
  },
  backToYard() {
    state.view = "yard";
    state.selectedPlantId = null;
    document.getElementById("sidebar").dataset.view = "yard";
    render();
  },
};

function render() {
  if (state.view === "bed") renderBed(state, actions);
  else {
    document.getElementById("sidebar").dataset.view = "yard";
    renderYard(state, actions);
  }
}

function setDate(value) {
  if (!value) return;
  state.on = value;
  dateInput.value = value;
  load();
}

dateInput.addEventListener("change", () => setDate(dateInput.value));
document.getElementById("today-btn").addEventListener("click", () => setDate(todayISO()));

document.addEventListener("keydown", (e) => {
  if (e.key === "Escape" && state.view === "bed" && state.selectedPlantId != null
      && !document.getElementById("rotation-dialog").open) {
    selectPlant(state, null);
  }
});

api.plants()
  .then((plants) => { state.plants = plants; })
  .catch((err) => toast(err.message, "error"))
  .finally(load);
