import { useCallback, useEffect, useRef, useState } from "react";

import { eventsUrl, type ComponentInfo, type Values } from "./api";

export type ConnectionStatus = "connecting" | "open" | "closed";

type EventMessage =
  | { type: "snapshot"; snapshot?: ComponentInfo[] }
  | { type: "update"; changes?: Values };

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
  const [values, setValues] = useState<Values>({});
  const [flashes, setFlashes] = useState<Record<string, number>>({});
  const [status, setStatus] = useState<ConnectionStatus>("connecting");
  const flashCounter = useRef(0);

  const flash = useCallback((paths: string[]) => {
    if (paths.length === 0) {
      return;
    }

    const ids = paths.map((path) => [path, ++flashCounter.current] as const);
    setFlashes((previous) => {
      const next = { ...previous };
      for (const [path, id] of ids) {
        next[path] = id;
      }
      return next;
    });
  }, []);

  useEffect(() => {
    let socket: WebSocket | undefined;
    let reconnect: number | undefined;
    let stopped = false;

    const connect = () => {
      setStatus("connecting");
      socket = new WebSocket(eventsUrl());

      socket.onopen = () => setStatus("open");

      socket.onclose = () => {
        setStatus("closed");
        if (!stopped) {
          reconnect = window.setTimeout(connect, reconnectDelay);
        }
      };

      socket.onerror = () => socket?.close();

      socket.onmessage = (event: MessageEvent<string>) => {
        const message = JSON.parse(event.data) as EventMessage;
        if (message.type === "snapshot") {
          const snapshot: Values = {};
          for (const component of message.snapshot ?? []) {
            for (const property of component.properties) {
              snapshot[property.path] = property.value;
            }
          }
          setValues(snapshot);
          return;
        }

        if (message.type === "update" && message.changes) {
          const changes = message.changes;
          setValues((previous) => ({ ...previous, ...changes }));
          flash(Object.keys(changes));
        }
      };
    };

    connect();

    return () => {
      stopped = true;
      window.clearTimeout(reconnect);
      socket?.close();
    };
  }, [flash]);

  return { values, flashes, status };
}
