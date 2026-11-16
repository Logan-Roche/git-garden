import { familyColor } from "../lib/garden.js";

export default function Swatch({ family }) {
  return <span className="swatch" style={{ background: familyColor(family) }} aria-hidden="true" />;
}
