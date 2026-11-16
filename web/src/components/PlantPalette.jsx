import { useMemo } from "react";
import { capitalize, familyColor } from "../lib/garden.js";
import Swatch from "./Swatch.jsx";

export default function PlantPalette({ plants, selected, planning, onSelect }) {
  // Group the catalog by botanical family, keeping the catalog's order.
  const families = useMemo(() => {
    const groups = new Map();
    for (const p of plants) {
      if (!groups.has(p.family)) groups.set(p.family, { label: p.family_label, plants: [] });
      groups.get(p.family).plants.push(p);
    }
    return [...groups];
  }, [plants]);

  return (
    <>
      <h2>Plants</h2>
      <p className="hint">
        {planning
          ? (selected
            ? `Click squares to plan ${selected.name} for next season. Press Esc when you're done.`
            : "Pick a plant, then click squares to sketch next season. Nothing is recorded until you plant it.")
          : (selected
            ? `Click an empty square to plant ${selected.name}. Press Esc when you're done.`
            : "Pick a plant, then click empty squares to plant it on the date shown above.")}
      </p>
      {families.map(([family, group]) => (
        <section className="family" key={family}>
          <h3><Swatch family={family} />{capitalize(group.label)}</h3>
          <div className="chips">
            {group.plants.map((p) => (
              <button
                key={p.id}
                type="button"
                className="chip"
                aria-pressed={p.id === selected?.id}
                style={{ "--chip": familyColor(family) }}
                onClick={() => onSelect(p.id)}
              >
                {p.name}
              </button>
            ))}
          </div>
        </section>
      ))}
    </>
  );
}
