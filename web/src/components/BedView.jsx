import { useEffect, useMemo, useState } from "react";
import { api } from "../lib/api.js";
import { squareLabel } from "../lib/garden.js";
import BedGrid from "./BedGrid.jsx";
import PlantPalette from "./PlantPalette.jsx";
import RotationDialog from "./RotationDialog.jsx";
import SquareDetails from "./SquareDetails.jsx";
import { useToast } from "./Toast.jsx";

const key = (row, col) => `${row}:${col}`;

// One bed up close. In the garden, clicking a square plants in it. While
// planning, clicking sketches next season instead, and nothing is recorded.
// `on` is the day shown: the header date, or planting day while planning.
export default function BedView({ bed, plants, plantings, plan, planning, on, reload, onBack }) {
  const toast = useToast();
  const [selectedPlantId, setSelectedPlantId] = useState(null);
  const [selectedSquare, setSelectedSquare] = useState(null);
  const [history, setHistory] = useState([]);
  // While a rotation warning is open: the check result and how to answer it.
  const [pendingRotation, setPendingRotation] = useState(null);

  // What's in each square of this bed on the day shown, and what's sketched.
  const occupants = useMemo(() => {
    const map = new Map();
    for (const p of plantings) {
      if (p.bed_id === bed.id) map.set(key(p.cell_row, p.cell_col), p);
    }
    return map;
  }, [plantings, bed.id]);

  const sketched = useMemo(() => {
    const map = new Map();
    for (const i of plan) {
      if (i.bed_id === bed.id) map.set(key(i.cell_row, i.cell_col), i);
    }
    return map;
  }, [plan, bed.id]);

  const selectedPlant = plants.find((p) => p.id === selectedPlantId) ?? null;
  const squareKey = selectedSquare && key(selectedSquare.row, selectedSquare.col);
  const occupant = squareKey ? occupants.get(squareKey) : undefined;
  const planned = squareKey ? sketched.get(squareKey) : undefined;

  // Refetch the square's history when it's selected and after every change.
  useEffect(() => {
    if (!selectedSquare) {
      setHistory([]);
      return;
    }
    let stale = false;
    api.history(bed.id, selectedSquare.row, selectedSquare.col)
      .then((h) => { if (!stale) setHistory(h.plantings ?? []); })
      .catch((err) => toast(err.message, "error"));
    return () => { stale = true; };
  }, [bed.id, selectedSquare, plantings, toast]);

  // Esc puts the plant down, unless the rotation warning is the thing being closed.
  useEffect(() => {
    function onKeyDown(e) {
      if (e.key === "Escape" && !pendingRotation) setSelectedPlantId(null);
    }
    document.addEventListener("keydown", onKeyDown);
    return () => document.removeEventListener("keydown", onKeyDown);
  }, [pendingRotation]);

  const confirmRotation = (check) =>
    new Promise((resolve) => setPendingRotation({ check, resolve }));

  // Both planting and sketching check rotation first, against the day shown.
  async function rotationAllows(plant) {
    const check = await api.rotationCheck(bed.id, plant.id, on);
    return check.ok || confirmRotation(check);
  }

  async function plantIn(row, col, plant) {
    try {
      if (!(await rotationAllows(plant))) return;
      await api.plant(bed.id, { plant_id: plant.id, cell_row: row, cell_col: col, planted_on: on });
      toast(`Planted ${plant.name} in ${squareLabel(row, col)}.`);
      await reload();
    } catch (err) {
      toast(err.message, "error");
    }
  }

  async function sketchIn(row, col, plant) {
    try {
      if (!(await rotationAllows(plant))) return;
      await api.sketch(bed.id, row, col, plant.id);
      toast(`${plant.name} is planned for ${squareLabel(row, col)}.`);
      await reload();
    } catch (err) {
      toast(err.message, "error");
    }
  }

  function onSquare(row, col) {
    setSelectedSquare({ row, col });
    if (!selectedPlant) return;

    if (planning) {
      if (sketched.get(key(row, col))?.plant_id !== selectedPlant.id) sketchIn(row, col, selectedPlant);
      return;
    }
    const here = occupants.get(key(row, col));
    if (here) {
      toast(`Square ${squareLabel(row, col)} already has ${here.plant_name}. Pull it first.`);
    } else {
      plantIn(row, col, selectedPlant);
    }
  }

  async function pull() {
    const label = squareLabel(selectedSquare.row, selectedSquare.col);
    try {
      await api.pull(occupant.id, on);
      toast(`Pulled ${occupant.plant_name} from ${label}.`);
      await reload();
    } catch (err) {
      toast(err.message, "error");
    }
  }

  async function unsketch() {
    try {
      await api.unsketch(bed.id, selectedSquare.row, selectedSquare.col);
      toast(`Took ${planned.plant_name} out of the plan.`);
      await reload();
    } catch (err) {
      toast(err.message, "error");
    }
  }

  async function rename(name) {
    try {
      await api.updateBed(bed.id, { name });
      await reload();
      return true;
    } catch (err) {
      toast(err.message, "error");
      return false;
    }
  }

  return (
    <>
      <aside className="sidebar">
        <PlantPalette
          plants={plants}
          selected={selectedPlant}
          planning={planning}
          onSelect={(id) => setSelectedPlantId((cur) => (cur === id ? null : id))}
        />
      </aside>

      <section className="stage">
        <BedGrid
          bed={bed}
          occupants={occupants}
          sketched={planning ? sketched : null}
          squareKey={key}
          selectedSquare={selectedSquare}
          placing={selectedPlant != null}
          onSquare={onSquare}
          onBack={onBack}
          onRename={rename}
        />
      </section>

      <aside className="details">
        <SquareDetails
          square={selectedSquare}
          occupant={occupant}
          planned={planned}
          planning={planning}
          history={history}
          on={on}
          onPull={pull}
          onUnsketch={unsketch}
        />
      </aside>

      <RotationDialog
        check={pendingRotation?.check}
        verb={planning ? "Plan" : "Plant"}
        onAnswer={(goAhead) => {
          pendingRotation.resolve(goAhead);
          setPendingRotation(null);
        }}
      />
    </>
  );
}
