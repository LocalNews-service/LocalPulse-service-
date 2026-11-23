import { request } from "./client";
import type { SitePage } from "@/types";

export function fetchSitePage(slug: string): Promise<SitePage> {
  return request<SitePage>(`/pages/${encodeURIComponent(slug)}`);
}

export function fetchEditorSitePages(token: string): Promise<SitePage[]> {
  return request<SitePage[]>("/editor/site-pages", { token });
}

export function fetchEditorSitePage(token: string, slug: string): Promise<SitePage> {
  return request<SitePage>(`/editor/site-pages/${encodeURIComponent(slug)}`, { token });
}

export function upsertSitePage(
  token: string,
  slug: string,
  payload: Omit<SitePage, "slug" | "updatedAt">,
): Promise<SitePage> {
  return request<SitePage>(`/editor/site-pages/${encodeURIComponent(slug)}`, {
    method: "PUT",
    body: payload,
    token,
  });
}
