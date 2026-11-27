import { request } from "./client";

export interface VitalsSample {
  metric: string;
  value: number;
  rating: string;
  path: string;
  deviceType: string;
  connection: string;
  visitorId: string;
}

export interface VitalsMetric {
  metric: string;
  p75: number;
  good: number;
  poor: number;
  total: number;
}

export interface VitalsPage {
  metric: string;
  path: string;
  p75: number;
  good: number;
  poor: number;
  total: number;
}

export interface VitalsReport {
  metrics: VitalsMetric[];
  pages: VitalsPage[];
  window: string;
}

export interface ExperimentAssignment {
  key: string;
  surface?: string;
  variant: string;
  active: boolean;
}

export interface ExperimentVariantStats {
  variant: string;
  exposures: number;
  clicks: number;
  clickRate: number;
}

export interface ExperimentResult {
  experiment: {
    id: string;
    key: string;
    name: string;
    surface: string;
    variants: string[];
    trafficPercent: number;
    isActive: boolean;
  };
  variants: ExperimentVariantStats[];
}

export function startSession(sessionId: string, deviceType: string): Promise<void> {
  return request<void>("/analytics/session", { method: "POST", body: { sessionId, deviceType }, keepalive: true });
}

export function sendVitals(sample: VitalsSample): Promise<void> {
  return request<void>("/analytics/vitals", { method: "POST", body: sample, keepalive: true });
}

export function fetchVitals(token: string, metric?: string): Promise<VitalsReport> {
  return request<VitalsReport>("/editor/analytics/vitals", { token, query: { metric } });
}

export function assignExperiment(key: string, visitorId: string): Promise<ExperimentAssignment> {
  return request<ExperimentAssignment>(`/experiments/${encodeURIComponent(key)}`, { query: { visitorId } });
}

export function trackExperiment(
  key: string,
  visitorId: string,
  variant: string,
  event: "exposure" | "click",
): Promise<void> {
  return request<void>("/experiments/track", {
    method: "POST",
    body: { key, visitorId, variant, event },
  });
}

export function fetchExperimentResult(token: string, key: string): Promise<ExperimentResult> {
  return request<ExperimentResult>(`/editor/experiments/${encodeURIComponent(key)}/results`, { token });
}
