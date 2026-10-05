import { api } from "./api.js";
import { todayISO, toast } from "./ui.js";
import { renderYard } from "./yard.js";

const state = {
  on: todayISO(),
  view: "yard",
  garden: null,
  plantings: [],
};

const dateInput = document.getElementById("on-date");
dateInput.value = state.on;

async function load(opts = {}) {
  try {
    const [garden, plantings] = await Promise.all([api.garden(), api.plantings(state.on)]);
    state.garden = garden;
    state.plantings = plantings;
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
  openBed() {
    toast("Planting inside a bed is coming in the next update.");
  },
};

function render() {
  renderYard(state, actions);
}

function setDate(value) {
  if (!value) return;
  state.on = value;
  dateInput.value = value;
  load();
}

dateInput.addEventListener("change", () => setDate(dateInput.value));
document.getElementById("today-btn").addEventListener("click", () => setDate(todayISO()));

load();
