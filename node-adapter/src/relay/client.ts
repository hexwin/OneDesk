import WebSocket from "ws";
import { EventEmitter } from "node:events";
import type { AdapterConfig } from "../config/index.js";
import { parseMessage, type RelayMessage } from "./protocol.js";

export interface RelayClientEvents {
  message: [RelayMessage];
  connected: [];
  disconnected: [Error?];
  error: [Error];
}

/**
 * Manages the WebSocket connection to the Go relay server.
 * Handles reconnection, heartbeat, and message framing.
 */
export class RelayClient extends EventEmitter<RelayClientEvents> {
  private ws: WebSocket | null = null;
  private config: AdapterConfig;
  private reconnectAttempts = 0;
  private heartbeatTimer: ReturnType<typeof setInterval> | null = null;
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  private closed = false;

  constructor(config: AdapterConfig) {
    super();
    this.config = config;
  }

  connect(): void {
    if (this.closed) return;
    if (this.ws) {
      this.ws.close();
      this.ws = null;
    }

    const ws = new WebSocket(this.config.relayWsUrl);

    ws.on("open", () => {
      this.ws = ws;
      this.reconnectAttempts = 0;
      this.startHeartbeat();
      this.emit("connected");
      console.log(`[relay] connected to ${this.config.relayWsUrl}`);
    });

    ws.on("message", (data) => {
      const raw = typeof data === "string" ? data : data.toString("utf-8");
      const msg = parseMessage(raw);
      if (msg) {
        this.emit("message", msg);
      }
    });

    ws.on("close", (code, reason) => {
      this.stopHeartbeat();
      this.ws = null;
      const err = new Error(`ws closed: ${code} ${reason}`);
      this.emit("disconnected", err);
      this.scheduleReconnect();
    });

    ws.on("error", (err) => {
      console.error("[relay] ws error:", err.message);
      this.emit("error", err);
    });
  }

  send(msg: unknown): boolean {
    if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
      return false;
    }
    this.ws.send(JSON.stringify(msg));
    return true;
  }

  close(): void {
    this.closed = true;
    this.stopHeartbeat();
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
    if (this.ws) {
      this.ws.close();
      this.ws = null;
    }
  }

  get connected(): boolean {
    return this.ws?.readyState === WebSocket.OPEN;
  }

  private startHeartbeat(): void {
    this.stopHeartbeat();
    this.heartbeatTimer = setInterval(() => {
      if (this.ws?.readyState === WebSocket.OPEN) {
        this.ws.ping();
      }
    }, this.config.heartbeatIntervalMs);
  }

  private stopHeartbeat(): void {
    if (this.heartbeatTimer) {
      clearInterval(this.heartbeatTimer);
      this.heartbeatTimer = null;
    }
  }

  private scheduleReconnect(): void {
    if (this.closed) return;
    if (this.reconnectAttempts >= this.config.maxReconnectAttempts) {
      console.error("[relay] max reconnect attempts reached, giving up");
      return;
    }
    const delay = this.config.reconnectDelayMs * Math.min(this.reconnectAttempts + 1, 5);
    this.reconnectAttempts++;
    console.log(`[relay] reconnecting in ${delay}ms (attempt ${this.reconnectAttempts})`);
    this.reconnectTimer = setTimeout(() => this.connect(), delay);
  }
}
