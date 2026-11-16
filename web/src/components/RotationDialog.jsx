import { useEffect, useRef } from "react";

// Shown when a planting would put a plant family back in a bed too soon.
// Answers true for "plant anyway", false for "pick something else" or Esc.
// `verb` is "Plant", or "Plan" while sketching next season.
export default function RotationDialog({ check, verb = "Plant", onAnswer }) {
  const ref = useRef(null);

  useEffect(() => {
    const dialog = ref.current;
    if (check && !dialog.open) {
      dialog.returnValue = "";
      dialog.showModal();
    }
  }, [check]);

  return (
    <dialog
      ref={ref}
      aria-labelledby="rotation-title"
      onClose={() => onAnswer(ref.current.returnValue === "plant")}
    >
      {check && (
        <form method="dialog">
          <h2 id="rotation-title">This bed had the {check.family_label} recently</h2>
          <p>{check.message}</p>
          <div className="dialog-actions">
            <button value="cancel" className="primary" autoFocus>Pick something else</button>
            <button value="plant" className="quiet">{verb} {check.plant} anyway</button>
          </div>
        </form>
      )}
    </dialog>
  );
}
