/**
 * JSON protocol messages exchanged between relay (Go) and adapter (Node).
 * These mirror the Go domain models in internal/domain/models.go.
 */

export interface RelayMessage {
  id: string;
  session_id?: string;
  type: string;
  payload?: unknown;
  created_at: string;
}

export interface RelaySession {
  id: string;
  peer?: string;
  created_at: string;
  updated_at: string;
}

// --- Outbound: adapter → relay ---

export interface CreateSessionRequest {
  type: "session.create";
  peer: string;
}

export interface SendPromptRequest {
  type: "prompt.send";
  session_id: string;
  prompt: string;
}

export interface CancelRequest {
  type: "session.cancel";
  session_id: string;
}

// --- Inbound: relay → adapter ---

export interface SessionCreatedEvent {
  type: "session.created";
  session_id: string;
}

export interface StreamStartEvent {
  type: "stream.start";
  session_id: string;
}

export interface StreamChunkEvent {
  type: "stream.chunk";
  session_id: string;
  content: string;
}

export interface StreamEndEvent {
  type: "stream.end";
  session_id: string;
  exit_code: number;
}

export interface ErrorEvent {
  type: "error";
  session_id?: string;
  error: string;
}

export type InboundEvent =
  | SessionCreatedEvent
  | StreamStartEvent
  | StreamChunkEvent
  | StreamEndEvent
  | ErrorEvent;

export function parseMessage(raw: string): RelayMessage | null {
  try {
    return JSON.parse(raw) as RelayMessage;
  } catch {
    return null;
  }
}
