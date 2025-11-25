// lib/session-events.ts
export type SessionEvent = {
  type: "401";
  count: number;
};

type Listener = (event: SessionEvent) => void;

const listeners = new Set<Listener>();

export function subscribeToSessionEvents(listener: Listener) {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

export function emitSession401(count: number) {
  const event: SessionEvent = { type: "401", count };
  listeners.forEach((listener) => listener(event));
}
