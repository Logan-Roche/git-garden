import { useCallback, useEffect, useRef, useState } from "react";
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
  const [timeline, setTimeline] = useState(null); // range for the season slider
  const [bedId, setBedId] = useState(null);  // null shows the yard
  const latestLoad = useRef(0);

  useEffect(() => {
    api.plants().then(setPlants).catch((err) => toast(err.message, "error"));
  }, [toast]);

  // Re-runs whenever the date changes; views also call it after a change.
  // Dragging the season slider starts many loads, so only the newest one
  // gets to update the screen.
  const reload = useCallback(async () => {
    const load = ++latestLoad.current;
    try {
      const [nextGarden, nextPlantings, nextTimeline] = await Promise.all([
        api.garden(), api.plantings(on), api.timeline(),
      ]);
      if (load !== latestLoad.current) return;
      setGarden(nextGarden);
      setPlantings(nextPlantings);
      setTimeline(nextTimeline);
    } catch (err) {
      if (load === latestLoad.current) toast(err.message, "error");
    }
  }, [on, toast]);

  useEffect(() => { reload(); }, [reload]);

  const bed = garden?.beds.find((b) => b.id === bedId);

  return (
    <>
      <TopBar on={on} onChange={setOn} timeline={timeline} />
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
