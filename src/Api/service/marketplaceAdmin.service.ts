import { apiFetch, authHeaders, parseJson } from "./apiClient";
import type { MarketplaceAd, MarketplaceAdStatus, MarketplaceUser } from "./marketplace.service";

export interface MarketplaceReportDto {
  id: string;
  reason: string;
  status: "PENDING" | "RESOLVED" | "DISMISSED";
  note?: string | null;
  createdAt: string;
  user: MarketplaceUser | null;
  ad: MarketplaceAd | null;
}

export async function fetchEditorMarketplaceAds(token: string, status?: MarketplaceAdStatus | "ALL") {
  const q = status && status !== "ALL" ? `?status=${encodeURIComponent(status)}` : "";
  const response = await apiFetch(`/api/editor/marketplace/ads${q}`, { headers: authHeaders(token) });
  return parseJson<{ data: MarketplaceAd[]; pagination: { total: number; page: number; limit: number; totalPages: number } }>(response);
}

export async function updateEditorMarketplaceAd(
  token: string,
  id: string,
  data: { status?: MarketplaceAdStatus; isPromoted?: boolean }
) {
  const response = await apiFetch(`/api/marketplace/ads/${encodeURIComponent(id)}`, {
    method: "PUT",
    headers: authHeaders(token),
    body: JSON.stringify({
      status: data.status,
      ...(typeof data.isPromoted === "boolean" ? { isPromoted: data.isPromoted } : {}),
    }),
  });
  return parseJson<MarketplaceAd>(response);
}

export async function fetchMarketplaceReports(token: string) {
  const response = await apiFetch("/api/editor/reports", { headers: authHeaders(token) });
  return parseJson<MarketplaceReportDto[]>(response);
}

export async function updateMarketplaceReport(
  token: string,
  id: string,
  data: { status: "PENDING" | "RESOLVED" | "DISMISSED"; hideAd?: boolean }
) {
  const response = await apiFetch(`/api/editor/reports/${encodeURIComponent(id)}`, {
    method: "PATCH",
    headers: authHeaders(token),
    body: JSON.stringify(data),
  });
  return parseJson<{ id: string; status: string }>(response);
}
