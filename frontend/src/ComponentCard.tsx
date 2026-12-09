import type { ComponentInfo, JsonValue, Values } from "./api";

function format(value: JsonValue | undefined): string {
  if (value === undefined) {
    return "";
  }

  if (value === null) {
    return "null";
  }

  if (typeof value === "object") {
    return JSON.stringify(value);
  }

  return String(value);
}

interface ListProps {
  items: object[];
}

function List({ items }: ListProps) {
  if (items.length === 0) {
    return <span className="value list-empty">empty</span>;
  }

  return (
    items.map((item, index) => (
      <div className="card">
        <table key={index} className="list-item">
          {Object.entries(item).map(([key, value]) => (
            <tr key={key}>
              <td>{key}</td>
              <td className="value-cell">{format(value)}</td>
            </tr>
          ))}
        </table>
      </div>
    ))
  );
}

interface ValueProps {
  path: string;
  value: JsonValue | undefined;
  flashes: Record<string, number>;
}

/** Renders a property value and blinks whenever it changes. */
function Value({ path, value, flashes }: ValueProps) {
  if (Array.isArray(value)) {
    return <List items={value} />;
  }

  const flash = flashes[path];

  return (
    // The key restarts the CSS animation whenever the value changes.
    <span key={flash ?? 0} className={flash === undefined ? "" : "flash"}>
      {format(value)}
    </span>
  );
}

interface ComponentCardProps {
  component: ComponentInfo;
  values: Values;
  flashes: Record<string, number>;
}

export default function ComponentCard({ component: component, values, flashes }: ComponentCardProps) {
  const live = (path: string, fallback: JsonValue) => (path in values ? values[path] : fallback);

  return (
    <section className="component">
      <header>
        <h2>{component.name}</h2>
        <span className="type">{component.type}</span>
      </header>
      <table>
        <tbody>
          {component.properties.map((property) => (
            <tr key={property.path}>
              <td className="name">{property.name}</td>
              <td className="kind">{property.kind}</td>
              <td className="type">{property.type}</td>
              <td className="value-cell">
                <Value
                  path={property.path}
                  value={live(property.path, property.value)}
                  flashes={flashes}
                />
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  );
}
