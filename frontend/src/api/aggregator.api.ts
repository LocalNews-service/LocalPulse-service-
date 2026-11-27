import { request } from "./client";

export type SourceKind = "RSS" | "API" | "AGENCY" | "PARTNER" | "OWN";
export type SourceTrust = "LICENSED" | "PARTNER" | "PUBLIC_RSS" | "OWN";
export type AggregatedStatus = "PENDING" | "APPROVED" | "REJECTED" | "DUPLICATE";

export interface NewsSource {
  id: string;
  slug: string;
  name: string;
  kind: SourceKind;
  trust: SourceTrust;
  url: string;
  homepage: string;
  defaultCategoryId: string | null;
  defaultLocalitySlug: string | null;
  isActive: boolean;
  allowFullText: boolean;
  maxPerCycle: number;
  lastFetchedAt: string | null;
  lastStatus: string;
  lastError: string;
  fetchedCount: number;
  publishedCount: number;
  createdAt: string;
}

export interface AggregatedItem {
  id: string;
  sourceId: string;
  sourceName: string;
  externalId: string;
  url: string;
  title: string;
  summary: string;
  content: string;
  imageUrl?: string;
  publishedAt: string;
  fetchedAt: string;
  status: AggregatedStatus;
  similarity: number;
  categoryId: string | null;
  localitySlug: string | null;
  postId: string | null;
  duplicateOfId: string | null;
  reviewedBy: string | null;
}

export interface AggregatorRun {
  id: string;
  startedAt: string;
  finishedAt: string | null;
  sources: number;
  fetched: number;
  stored: number;
  duplicates: number;
  autoPublished: number;
  errors: number;
  note: string;
}

export interface AggregatorReport {
  pending: number;
  sources: number;
  activeSources: number;
  published7d: number;
  runs: AggregatorRun[];
}

export interface SourceInput {
  slug?: string;
  name: string;
  kind: SourceKind;
  trust: SourceTrust;
  url: string;
  apiKey?: string;
  homepage?: string;
  defaultCategoryId?: string;
  defaultLocalitySlug?: string;
  isActive: boolean;
  allowFullText: boolean;
  maxPerCycle: number;
}

export function fetchNewsSources(token: string): Promise<NewsSource[]> {
  return request<NewsSource[]>("/editor/aggregator/sources", { token });
}

export function saveNewsSource(token: string, input: SourceInput): Promise<NewsSource> {
  return request<NewsSource>("/editor/aggregator/sources", { method: "POST", token, body: input });
}

export function deleteNewsSource(token: string, id: string): Promise<void> {
  return request<void>(`/editor/aggregator/sources/${encodeURIComponent(id)}`, { method: "DELETE", token });
}

export function fetchAggregatedItems(
  token: string,
  status?: AggregatedStatus,
  limit = 50,
): Promise<AggregatedItem[]> {
  return request<AggregatedItem[]>("/editor/aggregator/items", { token, query: { status, limit } });
}

export function reviewAggregatedItem(
  token: string,
  id: string,
  status: Extract<AggregatedStatus, "APPROVED" | "REJECTED" | "DUPLICATE">,
): Promise<void> {
  return request<void>(`/editor/aggregator/items/${encodeURIComponent(id)}/review`, {
    method: "POST",
    token,
    body: { status },
  });
}

export function publishAggregatedItem(token: string, id: string): Promise<{ postId: string }> {
  return request<{ postId: string }>(`/editor/aggregator/items/${encodeURIComponent(id)}/publish`, {
    method: "POST",
    token,
  });
}

export interface SourceTest {
  ok: boolean;
  entries: number;
  sample: string;
}

export function testNewsSource(token: string, id: string): Promise<SourceTest> {
  return request<SourceTest>(`/editor/aggregator/sources/${encodeURIComponent(id)}/test`, {
    method: "POST",
    token,
    timeoutMs: 60_000,
  });
}

export function runAggregatorCycle(token: string): Promise<AggregatorRun> {
  return request<AggregatorRun>("/editor/aggregator/cycle", { method: "POST", token, timeoutMs: 240_000 });
}

export function fetchAggregatorReport(token: string): Promise<AggregatorReport> {
  return request<AggregatorReport>("/editor/aggregator/report", { token });
}

export interface DeskCheck {
  duplicate: boolean;
  similarity: number;
  match: string;
  threshold: number;
}

export function checkDeskTitle(token: string, title: string): Promise<DeskCheck> {
  return request<DeskCheck>("/editor/aggregator/check", { token, query: { title } });
}

export function recordDeskPost(
  token: string,
  payload: {
    postId: string;
    title: string;
    summary?: string;
    content?: string;
    categoryId?: string;
    localitySlug?: string;
  },
): Promise<void> {
  return request<void>("/editor/aggregator/desk", { method: "POST", token, body: payload });
}
