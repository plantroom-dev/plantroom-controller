import type { EntityInfo, JsonValue, Values } from "./api";

function format(value: JsonValue | undefined): string {
  if (value === undefined) {
    return "";
  }

  if (value === null) {
    return "null";
  }

  return String(value);
}

interface ValueProps {
  path: string;
  value: JsonValue | undefined;
  flashes: Record<string, number>;
}

/** Renders a property value and blinks whenever it changes. */
function Value({ path, value, flashes }: ValueProps) {
  const flash = flashes[path];

  return (
    // The key restarts the CSS animation whenever the value changes.
    <span key={flash ?? 0} className={flash === undefined ? "value" : "value flash"}>
      {format(value)}
    </span>
  );
}

interface EntityCardProps {
  entity: EntityInfo;
  values: Values;
  flashes: Record<string, number>;
}

export default function EntityCard({ entity, values, flashes }: EntityCardProps) {
  const live = (path: string, fallback: JsonValue) => (path in values ? values[path] : fallback);

  return (
    <section className="entity">
      <header>
        <h2>{entity.name}</h2>
        <span className="type">{entity.type}</span>
      </header>
      <table>
        <tbody>
          {entity.properties.map((property) => (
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
