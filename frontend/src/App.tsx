import { useEffect, useState } from "react";

import { fetchDashboard, fetchState, pressButton, updateToggle, type Dashboard, type State } from "./api";
import ComponentCard from "./ComponentCard";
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

  const update = (id: string, state: boolean) => {
    setError(undefined);
    updateToggle(id, state).catch((e: unknown) => setError(String(e)));
  };

  return (
    <div className="app">
      <header className="topbar">
        <h1>Plantroom</h1>
        <span className={`status status-${status}`}>{status}</span>
      </header>

      {error && <p className="error">{error}</p>}

      {dashboard && (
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
          {dashboard.toggles.map((toggle) => {
            const path = `${toggle.id}.Output`;
            const output = values[path];
            const flash = flashes[path];

            return (
              <label
                htmlFor={toggle.id}
                className={flash === undefined ? undefined : "flash"}
                key={flash ?? 0}
              >
                <input
                  id={toggle.id}
                  type="checkbox"
                  checked={typeof output === "boolean" ? output : toggle.state}
                  onChange={(e) => update(toggle.id, e.currentTarget.checked)}
                />
                {toggle.label}
              </label>
            );
          })}
        </section>
      )}

      {state && (
        <section className="components">
          {state.components.map((component) => (
            <ComponentCard key={component.name} component={component} values={values} flashes={flashes} />
          ))}
        </section>
      )}
    </div>
  );
}
