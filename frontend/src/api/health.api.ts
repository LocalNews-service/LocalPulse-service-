import { request } from "./client";
import type { HealthStatus } from "@/types";

export function fetchHealth(): Promise<HealthStatus> {
  return request<HealthStatus>("/health");
}
