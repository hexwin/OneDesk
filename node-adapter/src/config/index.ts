export interface AdapterConfig {
  /** Relay WebSocket URL, e.g. ws://localhost:9100/ws */
  relayWsUrl: string;
  /** Relay HTTP base for health checks, e.g. http://localhost:9100 */
  relayHttpUrl: string;
  /** How often to ping the relay (ms) */
  heartbeatIntervalMs: number;
  /** Reconnect delay on disconnect (ms) */
  reconnectDelayMs: number;
  /** Max reconnect attempts before giving up */
  maxReconnectAttempts: number;
}

export function loadConfig(): AdapterConfig {
  return {
    relayWsUrl: env("RELAY_WS_URL", "ws://localhost:9100/ws"),
    relayHttpUrl: env("RELAY_HTTP_URL", "http://localhost:9100"),
    heartbeatIntervalMs: intEnv("HEARTBEAT_INTERVAL_MS", 15_000),
    reconnectDelayMs: intEnv("RECONNECT_DELAY_MS", 3_000),
    maxReconnectAttempts: intEnv("MAX_RECONNECT_ATTEMPTS", 10),
  };
}

function env(key: string, fallback: string): string {
  return process.env[key] || fallback;
}

function intEnv(key: string, fallback: number): number {
  const v = process.env[key];
  if (!v) return fallback;
  const n = parseInt(v, 10);
  return isNaN(n) || n <= 0 ? fallback : n;
}
