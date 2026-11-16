import { formatDate } from "../lib/garden.js";

const DAY_MS = 24 * 60 * 60 * 1000;
const THUMB_PX = 18; // keep in step with .season-slider input's thumb size

// The slider works in whole days since 1970, which keeps date math exact.
const toDay = (iso) =>
  Date.UTC(Number(iso.slice(0, 4)), Number(iso.slice(5, 7)) - 1, Number(iso.slice(8, 10))) / DAY_MS;
const fromDay = (day) => new Date(day * DAY_MS).toISOString().slice(0, 10);

// Drag through every day the garden has a record for; the garden redraws as
// it moves. The year labels jump to the middle of that summer.
export default function SeasonSlider({ timeline, on, onChange }) {
  const current = toDay(on);
  const start = Math.min(toDay(timeline.first), current);
  const end = Math.max(toDay(timeline.last), current, start + 1);

  // Where a day sits along the track, allowing for the thumb's width.
  const position = (day) => {
    const fraction = (day - start) / (end - start);
    return `calc(${fraction * 100}% + ${(0.5 - fraction) * THUMB_PX}px)`;
  };

  return (
    <div className="season-slider">
      <input
        type="range"
        min={start}
        max={end}
        value={current}
        aria-label="Season"
        aria-valuetext={formatDate(on)}
        onChange={(e) => onChange(fromDay(Number(e.target.value)))}
      />
      <div className="season-ticks">
        {timeline.seasons.map((year) => {
          const summer = Math.min(Math.max(toDay(`${year}-07-01`), start), end);
          return (
            <button
              key={year}
              type="button"
              className={on.startsWith(String(year)) ? "current" : undefined}
              style={{ left: position(summer) }}
              aria-label={`Show summer ${year}`}
              onClick={() => onChange(fromDay(summer))}
            >
              {year}
            </button>
          );
        })}
      </div>
    </div>
  );
}
