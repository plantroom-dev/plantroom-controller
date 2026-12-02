import { useEffect, useState } from "react";

import { fetchDashboard, fetchState, pressButton, type Dashboard, type State } from "./api";
import EntityCard from "./EntityCard";
import { useLiveValues } from "./useLiveValues";
import "./app.css";

export default function App() {
  const [state, setState] = useState<State>();
  const [dashboard, setDashboard] = useState<Dashboard>();
  const [error, setError] = useState<string>();
  const { values, flashes, status } = useLiveValues();

  useEffect(() => {
    Promise.all([fetchState(), fetchDashboard()])
      .then(([nextState, nextDashboard]) => {
        setState(nextState);
        setDashboard(nextDashboard);
      })
      .catch((e: unknown) => setError(String(e)));
  }, []);

  const press = (id: string) => {
    setError(undefined);
    pressButton(id).catch((e: unknown) => setError(String(e)));
  };

  return (
    <div className="app">
      <header className="topbar">
        <h1>Plantroom</h1>
        <span className={`status status-${status}`}>{status}</span>
      </header>

      {error && <p className="error">{error}</p>}

      {dashboard && dashboard.buttons.length > 0 && (
        <section className="dashboard">
          {dashboard.buttons.map((button) => {
            const flash = flashes[`${button.id}.Pressed`];

            return (
              <button
                key={`${button.id}-${flash ?? 0}`}
                className={flash === undefined ? undefined : "flash"}
                onClick={() => press(button.id)}
              >
                {button.label}
              </button>
            );
          })}
        </section>
      )}

      {state && (
        <section className="entities">
          {state.entities.map((entity) => (
            <EntityCard key={entity.name} entity={entity} values={values} flashes={flashes} />
          ))}
        </section>
      )}
    </div>
  );
}
