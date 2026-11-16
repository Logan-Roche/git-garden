import { createContext, useCallback, useContext, useEffect, useRef, useState } from "react";

const ToastContext = createContext(() => {});

// Any component can call useToast()(message, "error") to show a short notice.
export const useToast = () => useContext(ToastContext);

export function ToastProvider({ children }) {
  const [current, setCurrent] = useState(null);
  const timer = useRef();

  const toast = useCallback((message, kind = "info") => {
    setCurrent({ message, kind });
    clearTimeout(timer.current);
    timer.current = setTimeout(() => setCurrent(null), kind === "error" ? 6000 : 3000);
  }, []);

  useEffect(() => () => clearTimeout(timer.current), []);

  return (
    <ToastContext.Provider value={toast}>
      {children}
      <div
        className={`toast${current?.kind === "error" ? " error" : ""}`}
        role="status"
        aria-live="polite"
        hidden={!current}
      >
        {current?.message}
      </div>
    </ToastContext.Provider>
  );
}
