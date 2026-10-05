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

export function todayISO() {
  const d = new Date();
  const pad = (n) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

export function formatDate(iso) {
  return new Date(`${iso}T00:00:00`).toLocaleDateString(undefined, {
    month: "short", day: "numeric", year: "numeric",
  });
}

const SVG_NS = "http://www.w3.org/2000/svg";

export function svgEl(tag, attrs = {}, children = []) {
  const node = document.createElementNS(SVG_NS, tag);
  for (const [k, v] of Object.entries(attrs)) node.setAttribute(k, v);
  for (const child of children) node.append(child);
  return node;
}

export function el(tag, attrs = {}, children = []) {
  const node = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (k === "class") node.className = v;
    else if (k.startsWith("on")) node.addEventListener(k.slice(2), v);
    else if (v === true) node.setAttribute(k, "");
    else if (v !== false && v != null) node.setAttribute(k, v);
  }
  for (const child of children) node.append(child);
  return node;
}

let toastTimer;
export function toast(message, kind = "info") {
  const node = document.getElementById("toast");
  node.textContent = message;
  node.className = `toast ${kind === "error" ? "error" : ""}`;
  node.hidden = false;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { node.hidden = true; }, kind === "error" ? 6000 : 3000);
}

export function svgPoint(svg, event) {
  const pt = svg.createSVGPoint();
  pt.x = event.clientX;
  pt.y = event.clientY;
  return pt.matrixTransform(svg.getScreenCTM().inverse());
}
