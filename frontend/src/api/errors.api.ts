import { request } from "./client";

export interface JsErrorSample {
  message: string;
  source: string;
  stack: string;
  path: string;
  deviceType: string;
  sessionId: string;
}

export interface JsErrorRate {
  sessions: number;
  errorSessions: number;
  rate: number;
  window: string;
}

export function sendJsError(sample: JsErrorSample): Promise<void> {
  return request<void>("/analytics/errors", { method: "POST", body: sample, keepalive: true });
}

export function fetchJsErrorRate(token: string): Promise<JsErrorRate> {
  return request<JsErrorRate>("/editor/analytics/errors", { token });
}
