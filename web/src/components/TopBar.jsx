import { todayISO } from "../lib/garden.js";
import SeasonSlider from "./SeasonSlider.jsx";

export default function TopBar({ mode, onMode, on, onChange, planDate, onPlanDate, timeline }) {
  const planning = mode === "plan";

  return (
    <header className={`topbar${planning ? " planning" : ""}`}>
      <p className="wordmark">Git Garden</p>

      <div className="mode-switch" role="group" aria-label="What to show">
        <button type="button" aria-pressed={!planning} onClick={() => onMode("garden")}>
          Garden
        </button>
        <button type="button" aria-pressed={planning} onClick={() => onMode("plan")}>
          Plan next season
        </button>
      </div>

      {planning ? (
        <div className="when">
          <label htmlFor="plan-date">Planting day</label>
          <input
            type="date"
            id="plan-date"
            required
            value={planDate}
            onChange={(e) => e.target.value && onPlanDate(e.target.value)}
          />
        </div>
      ) : (
        <>
          {timeline && <SeasonSlider timeline={timeline} on={on} onChange={onChange} />}
          <div className="when">
            <label htmlFor="on-date">Showing the garden on</label>
            <input
              type="date"
              id="on-date"
              required
              value={on}
              onChange={(e) => e.target.value && onChange(e.target.value)}
            />
            <button type="button" className="quiet" onClick={() => onChange(todayISO())}>
              Today
            </button>
          </div>
        </>
      )}
    </header>
  );
}
