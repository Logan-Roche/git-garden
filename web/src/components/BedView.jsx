import { useEffect, useMemo, useState } from "react";
import { api } from "../lib/api.js";
import { squareLabel } from "../lib/garden.js";
import BedGrid from "./BedGrid.jsx";
import PlantPalette from "./PlantPalette.jsx";
import RotationDialog from "./RotationDialog.jsx";
import SquareDetails from "./SquareDetails.jsx";
import { useToast } from "./Toast.jsx";

const key = (row, col) => `${row}:${col}`;

export default function BedView({ bed, plants, plantings, on, reload, onBack }) {
  const toast = useToast();
  const [selectedPlantId, setSelectedPlantId] = useState(null);
  const [selectedSquare, setSelectedSquare] = useState(null);
  const [history, setHistory] = useState([]);
  // While a rotation warning is open: the check result and how to answer it.
  const [pendingRotation, setPendingRotation] = useState(null);

  // What's in each square of this bed on the date shown.
  const occupants = useMemo(() => {
    const map = new Map();
    for (const p of plantings) {
      if (p.bed_id === bed.id) map.set(key(p.cell_row, p.cell_col), p);
    }
    return map;
  }, [plantings, bed.id]);

  const selectedPlant = plants.find((p) => p.id === selectedPlantId) ?? null;
  const occupant = selectedSquare
    ? occupants.get(key(selectedSquare.row, selectedSquare.col))
    : undefined;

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

  async function plantIn(row, col, plant) {
    try {
      const check = await api.rotationCheck(bed.id, plant.id, on);
      if (!check.ok && !(await confirmRotation(check))) return;
      await api.plant(bed.id, { plant_id: plant.id, cell_row: row, cell_col: col, planted_on: on });
      toast(`Planted ${plant.name} in ${squareLabel(row, col)}.`);
      await reload();
    } catch (err) {
      toast(err.message, "error");
    }
  }

  function onSquare(row, col) {
    setSelectedSquare({ row, col });
    if (!selectedPlant) return;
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
          onSelect={(id) => setSelectedPlantId((cur) => (cur === id ? null : id))}
        />
      </aside>

      <section className="stage">
        <BedGrid
          bed={bed}
          occupants={occupants}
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
          history={history}
          on={on}
          onPull={pull}
        />
      </aside>

      <RotationDialog
        check={pendingRotation?.check}
        onAnswer={(plantAnyway) => {
          pendingRotation.resolve(plantAnyway);
          setPendingRotation(null);
        }}
      />
    </>
  );
}
