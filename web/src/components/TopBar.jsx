import { todayISO } from "../lib/garden.js";
import SeasonSlider from "./SeasonSlider.jsx";

export default function TopBar({ on, onChange, timeline }) {
  return (
    <header className="topbar">
      <p className="wordmark">Git Garden</p>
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
    </header>
  );
}
