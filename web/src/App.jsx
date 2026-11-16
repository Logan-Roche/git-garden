import { useCallback, useEffect, useRef, useState } from "react";
import BedView from "./components/BedView.jsx";
import CompareView from "./components/CompareView.jsx";
import { useToast } from "./components/Toast.jsx";
import TopBar from "./components/TopBar.jsx";
import YardView from "./components/YardView.jsx";
import { api } from "./lib/api.js";
import { nextSpringISO, todayISO } from "./lib/garden.js";

export default function App() {
  const toast = useToast();
  const [mode, setMode] = useState("garden"); // "garden", or "plan" to sketch next season
  const [on, setOn] = useState(todayISO);    // the day the garden is shown on
  const [planDate, setPlanDate] = useState(nextSpringISO); // when the sketch would go in
  const [plants, setPlants] = useState([]);  // catalog
  const [garden, setGarden] = useState(null);
  const [plantings, setPlantings] = useState([]); // everything in the ground on the day shown
  const [plan, setPlan] = useState([]);      // the sketch for next season
  const [timeline, setTimeline] = useState(null); // range for the season slider
  const [bedId, setBedId] = useState(null);  // null shows the yard
  const [comparing, setComparing] = useState(false);
  const latestLoad = useRef(0);

  const planning = mode === "plan";
  // While planning, the garden is shown as it will stand on planting day.
  const shownOn = planning ? planDate : on;

  useEffect(() => {
    api.plants().then(setPlants).catch((err) => toast(err.message, "error"));
  }, [toast]);

  // Re-runs whenever the date changes; views also call it after a change.
  // Dragging the season slider starts many loads, so only the newest one
  // gets to update the screen.
  const reload = useCallback(async () => {
    const load = ++latestLoad.current;
    try {
      const [nextGarden, nextPlantings, nextTimeline, nextPlan] = await Promise.all([
        api.garden(), api.plantings(shownOn), api.timeline(), api.plan(),
      ]);
      if (load !== latestLoad.current) return;
      setGarden(nextGarden);
      setPlantings(nextPlantings);
      setTimeline(nextTimeline);
      setPlan(nextPlan);
    } catch (err) {
      if (load === latestLoad.current) toast(err.message, "error");
    }
  }, [shownOn, toast]);

  useEffect(() => { reload(); }, [reload]);

  const bed = garden?.beds.find((b) => b.id === bedId);

  function openBed(id) {
    setComparing(false);
    setBedId(id);
  }

  function changeMode(next) {
    setComparing(false);
    setMode(next);
  }

  // Once the sketch is in the ground, show the garden on the day it went in.
  function planted(date) {
    setMode("garden");
    setOn(date);
  }

  return (
    <>
      <TopBar
        mode={mode}
        onMode={changeMode}
        on={on}
        onChange={setOn}
        planDate={planDate}
        onPlanDate={setPlanDate}
        timeline={timeline}
      />
      <main className={`layout${bed || comparing ? " with-details" : ""}`}>
        {garden && (comparing ? (
          <CompareView
            garden={garden}
            on={on}
            onChangeOn={setOn}
            onBack={() => setComparing(false)}
          />
        ) : bed ? (
          <BedView
            key={bed.id}
            bed={bed}
            plants={plants}
            plantings={plantings}
            plan={plan}
            planning={planning}
            on={shownOn}
            reload={reload}
            onBack={() => setBedId(null)}
          />
        ) : (
          <YardView
            garden={garden}
            plantings={plantings}
            plan={plan}
            planning={planning}
            reload={reload}
            onOpenBed={openBed}
            onCompare={() => setComparing(true)}
            onPlanted={planted}
          />
        ))}
      </main>
    </>
  );
}
