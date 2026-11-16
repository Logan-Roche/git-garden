import { useEffect, useMemo, useState } from "react";
import { api } from "../lib/api.js";
import { formatDate } from "../lib/garden.js";
import GardenSnapshot from "./GardenSnapshot.jsx";
import Swatch from "./Swatch.jsx";
import { useToast } from "./Toast.jsx";

const yearBefore = (iso) => `${Number(iso.slice(0, 4)) - 1}${iso.slice(4)}`;

const changeKey = (c) => `${c.bed_id}:${c.cell_row}:${c.cell_col}`;

// Two days side by side. "After" is the date in the header, so the season
// slider moves the right-hand garden; "Before" defaults to a year earlier.
export default function CompareView({ garden, on, onChangeOn, onBack }) {
  const toast = useToast();
  const [from, setFrom] = useState(() => yearBefore(on));
  const [result, setResult] = useState(null);

  useEffect(() => {
    let stale = false;
    api.compare(from, on)
      .then((r) => { if (!stale) setResult(r); })
      .catch((err) => toast(err.message, "error"));
    return () => { stale = true; };
  }, [from, on, toast]);

  const highlight = useMemo(() => new Set(result?.changes.map(changeKey)), [result]);

  // Changes grouped by bed, in bed order.
  const byBed = useMemo(() => {
    const groups = new Map();
    for (const c of result?.changes ?? []) {
      if (!groups.has(c.bed_id)) groups.set(c.bed_id, { name: c.bed_name, changes: [] });
      groups.get(c.bed_id).changes.push(c);
    }
    return [...groups.values()];
  }, [result]);

  return (
    <>
      <aside className="sidebar">
        <h2>Compare seasons</h2>
        <p className="hint">
          See two days in the garden side by side. Squares that changed are outlined.
        </p>
        <div className="compare-dates">
          <label htmlFor="compare-from">Before</label>
          <input
            id="compare-from"
            type="date"
            required
            value={from}
            onChange={(e) => e.target.value && setFrom(e.target.value)}
          />
          <label htmlFor="compare-to">After</label>
          <input
            id="compare-to"
            type="date"
            required
            value={on}
            onChange={(e) => e.target.value && onChangeOn(e.target.value)}
          />
        </div>
        <button type="button" className="quiet" onClick={() => setFrom(yearBefore(on))}>
          Same day, a year earlier
        </button>
        <button type="button" className="quiet back" onClick={onBack}>Back to yard</button>
      </aside>

      <section className="stage">
        <div className="compare-maps">
          <figure>
            <figcaption>{formatDate(from)}</figcaption>
            <GardenSnapshot
              garden={garden}
              plantings={result?.before ?? []}
              highlight={highlight}
              label={`The garden on ${formatDate(from)}`}
            />
          </figure>
          <figure>
            <figcaption>{formatDate(on)}</figcaption>
            <GardenSnapshot
              garden={garden}
              plantings={result?.after ?? []}
              highlight={highlight}
              label={`The garden on ${formatDate(on)}`}
            />
          </figure>
        </div>
      </section>

      <aside className="details">
        <h2>What changed</h2>
        {result && (
          <p className="hint">
            {result.changes.length === 0
              ? "Nothing changed between these two days."
              : `${result.changes.length} ${result.changes.length === 1 ? "square" : "squares"} changed.`}
          </p>
        )}
        {byBed.map((group) => (
          <section key={group.name} className="change-group">
            <h3>{group.name}</h3>
            <ul className="changes">
              {group.changes.map((c) => (
                <li key={changeKey(c)}>
                  <span className="square-tag">{c.square}</span>
                  <ChangeText change={c} />
                </li>
              ))}
            </ul>
          </section>
        ))}
      </aside>
    </>
  );
}

function PlantName({ planting }) {
  if (!planting) return <span className="empty">empty</span>;
  return <span className="plant"><Swatch family={planting.family} />{planting.plant_name}</span>;
}

function ChangeText({ change: c }) {
  if (c.kind === "changed" && c.before.plant_id === c.after.plant_id) {
    return <span className="change"><PlantName planting={c.after} /> <em>replanted</em></span>;
  }
  return (
    <span className="change">
      <PlantName planting={c.before} />
      <span aria-label="became"> → </span>
      <PlantName planting={c.after} />
    </span>
  );
}
