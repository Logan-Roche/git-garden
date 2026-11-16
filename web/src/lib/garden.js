// One planting square is one foot; the API measures everything in inches.
export const FOOT = 12;

// Colors come from the vegetables themselves, one per botanical family, so
// two plants that shouldn't follow each other share a color on the map.
export const FAMILY_COLORS = {
  Solanaceae: "#c4452d",     // tomato
  Brassicaceae: "#56778a",   // cabbage
  Fabaceae: "#7f9e3b",       // pea
  Cucurbitaceae: "#d9a21b",  // squash
  Amaryllidaceae: "#9c6aa8", // red onion
  Apiaceae: "#e07a1f",       // carrot
  Amaranthaceae: "#a8324a",  // beet
  Asteraceae: "#76b37f",     // lettuce
  Poaceae: "#cdb85a",        // corn
  Lamiaceae: "#3f7f6b",      // basil
};

export const familyColor = (family) => FAMILY_COLORS[family] || "#888";

export const squareLabel = (row, col) => String.fromCharCode(65 + row) + (col + 1);

export const capitalize = (s) => s.charAt(0).toUpperCase() + s.slice(1);

export function todayISO() {
  const d = new Date();
  const pad = (n) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

// Mid-April: this year's if it's still ahead, otherwise next year's.
export function nextSpringISO() {
  const today = todayISO();
  const year = Number(today.slice(0, 4));
  const thisSpring = `${year}-04-15`;
  return today < thisSpring ? thisSpring : `${year + 1}-04-15`;
}

export function formatDate(iso) {
  return new Date(`${iso}T00:00:00`).toLocaleDateString(undefined, {
    month: "short", day: "numeric", year: "numeric",
  });
}

// Converts a pointer event's screen position into the SVG's own units.
export function svgPoint(svg, event) {
  const pt = svg.createSVGPoint();
  pt.x = event.clientX;
  pt.y = event.clientY;
  return pt.matrixTransform(svg.getScreenCTM().inverse());
}
