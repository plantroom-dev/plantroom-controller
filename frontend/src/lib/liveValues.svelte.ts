import { onMount } from "svelte";

import { eventsUrl, type ComponentInfo, type Values } from "./api";

export type ConnectionStatus = "connecting" | "open" | "closed";

type EventMessage =
  | { type: "snapshot"; snapshot: ComponentInfo[] }
  | { type: "update"; changes: Values };

export interface LiveValues {
  values: Values;
  /** Path of every property that changed recently, mapped to the id of its last change. */
  flashes: Record<string, number>;
  status: ConnectionStatus;
}

const reconnectDelay = 1000;

/**
 * Keeps the values of all properties in sync with the runtime and tracks which properties changed recently so the UI
 * can indicate the change.
 */
export function useLiveValues(): LiveValues {
  const live = $state<LiveValues>({ values: {}, flashes: {}, status: "connecting" });
  let flashCounter = 0;

  onMount(() => {
    let socket: WebSocket | undefined;
    let reconnect: number | undefined;
    let stopped = false;

    const connect = () => {
      live.status = "connecting";
      socket = new WebSocket(eventsUrl());

      socket.onopen = () => (live.status = "open");

      socket.onclose = () => {
        live.status = "closed";
        if (!stopped) {
          reconnect = window.setTimeout(connect, reconnectDelay);
        }
      };

      socket.onerror = () => socket?.close();

      socket.onmessage = (event: MessageEvent<string>) => {
        const message = JSON.parse(event.data) as EventMessage;
        if (message.type === "snapshot") {
          live.values = Object.fromEntries(
            message.snapshot.flatMap((component) =>
              component.properties.map((property) => [property.path, property.value]),
            ),
          );
        } else if (message.type === "update") {
          for (const [path, value] of Object.entries(message.changes)) {
            live.values[path] = value;
            live.flashes[path] = ++flashCounter;
          }
        }
      };
    };

    connect();

    return () => {
      stopped = true;
      window.clearTimeout(reconnect);
      socket?.close();
    };
  });

  return live;
}
