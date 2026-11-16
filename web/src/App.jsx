import { useCallback, useEffect, useState } from "react";
import BedView from "./components/BedView.jsx";
import { useToast } from "./components/Toast.jsx";
import TopBar from "./components/TopBar.jsx";
import YardView from "./components/YardView.jsx";
import { api } from "./lib/api.js";
import { todayISO } from "./lib/garden.js";

export default function App() {
  const toast = useToast();
  const [on, setOn] = useState(todayISO);    // the day the garden is shown on
  const [plants, setPlants] = useState([]);  // catalog
  const [garden, setGarden] = useState(null);
  const [plantings, setPlantings] = useState([]); // everything in the ground on `on`
  const [bedId, setBedId] = useState(null);  // null shows the yard

  useEffect(() => {
    api.plants().then(setPlants).catch((err) => toast(err.message, "error"));
  }, [toast]);

  // Re-runs whenever the date changes; views also call it after a change.
  const reload = useCallback(async () => {
    try {
      const [nextGarden, nextPlantings] = await Promise.all([api.garden(), api.plantings(on)]);
      setGarden(nextGarden);
      setPlantings(nextPlantings);
    } catch (err) {
      toast(err.message, "error");
    }
  }, [on, toast]);

  useEffect(() => { reload(); }, [reload]);

  const bed = garden?.beds.find((b) => b.id === bedId);

  return (
    <>
      <TopBar on={on} onChange={setOn} />
      <main className={`layout${bed ? " with-details" : ""}`}>
        {garden && (bed ? (
          <BedView
            key={bed.id}
            bed={bed}
            plants={plants}
            plantings={plantings}
            on={on}
            reload={reload}
            onBack={() => setBedId(null)}
          />
        ) : (
          <YardView garden={garden} plantings={plantings} reload={reload} onOpenBed={setBedId} />
        ))}
      </main>
    </>
  );
}
