export type PropertyKind = "input" | "output" | "config";

export type PropertyType = "any" | "bool" | "int" | "real" | "string";

export type JsonValue = boolean | number | string | null;

export interface PropertyInfo {
  path: string;
  name: string;
  kind: PropertyKind;
  type: PropertyType;
  value: JsonValue;
}

export interface ComponentInfo {
  name: string;
  type: string;
  description: string;
  properties: PropertyInfo[];
}

export interface State {
  components: ComponentInfo[];
}

export interface DashboardButton {
  id: string;
  label: string;
}

export interface DashboardToggle {
  id: string;
  label: string;
  state: boolean;
}

export interface Dashboard {
  buttons: DashboardButton[];
  toggles: DashboardToggle[];
}

export interface Program {
  modules: Record<string, string>;
}

/** Values of every property, keyed by the full property path. */
export type Values = Record<string, JsonValue>;

async function get<T>(url: string): Promise<T> {
  const response = await fetch(url);
  if (!response.ok) {
    throw new Error(`${response.status} ${response.statusText} for ${url}`);
  }

  return (await response.json()) as T;
}

export function fetchState(): Promise<State> {
  return get<State>("/api/state");
}

export function fetchDashboard(): Promise<Dashboard> {
  return get<Dashboard>("/api/dashboard");
}

export function fetchProgram(): Promise<Program> {
  return get<Program>("/api/program");
}

export class ProgramError extends Error {}

export async function updateProgram(program: Program): Promise<void> {
  const response = await fetch("/api/program", {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(program),
  });
  if (!response.ok) {
    const body = (await response.json().catch(() => undefined)) as { error?: string } | undefined;
    if (response.status === 400 && body?.error) {
      throw new ProgramError(body.error);
    }

    throw new Error(body?.error ?? `${response.status} ${response.statusText} updating the program`);
  }
}

export function pressButton(id: string): Promise<void> {
  return fetch(`/api/dashboard/buttons/${encodeURIComponent(id)}/press`, { method: "POST" }).then(
    (response) => {
      if (!response.ok) {
        throw new Error(`${response.status} ${response.statusText} pressing ${id}`);
      }
    },
  );
}

export function updateToggle(id: string, state: boolean): Promise<void> {
  return fetch(`/api/dashboard/toggles/${encodeURIComponent(id)}/update?state=${encodeURIComponent(state)}`, { method: "POST" }).then(
    (response) => {
      if (!response.ok) {
        throw new Error(`${response.status} ${response.statusText} updating ${id}`);
      }
    },
  );
}

export function eventsUrl(): string {
  const url = new URL("/api/events", window.location.href);
  url.protocol = url.protocol === "https:" ? "wss:" : "ws:";
  return url.toString();
}
