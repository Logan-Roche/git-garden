import { formatDate, squareLabel } from "../lib/garden.js";
import Swatch from "./Swatch.jsx";

export default function SquareDetails({ square, occupant, history, on, onPull }) {
  if (!square) {
    return (
      <>
        <h2>Square history</h2>
        <p className="hint">Click any square to see everything that has grown there.</p>
      </>
    );
  }

  return (
    <>
      <h2>Square {squareLabel(square.row, square.col)}</h2>

      {occupant ? (
        <div className="now">
          <p className="now-plant"><Swatch family={occupant.family} />{occupant.plant_name}</p>
          <p className="hint">In the ground since {formatDate(occupant.planted_on)}.</p>
          <button type="button" className="quiet" onClick={onPull}>
            Pull it out on {formatDate(on)}
          </button>
        </div>
      ) : (
        <p className="hint">Empty on {formatDate(on)}.</p>
      )}

      <h3 className="history-title">Everything grown here</h3>
      {history.length === 0 ? (
        <p className="hint">Nothing yet.</p>
      ) : (
        <ol className="history">
          {history.map((p) => (
            <li key={p.id}>
              <Swatch family={p.family} />
              <div>
                <strong>{p.plant_name}</strong>
                <span className="dates">
                  {formatDate(p.planted_on)} – {p.removed_on ? formatDate(p.removed_on) : "still growing"}
                </span>
              </div>
            </li>
          ))}
        </ol>
      )}
    </>
  );
}
