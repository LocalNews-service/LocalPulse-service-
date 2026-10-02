import { apiFetch, authHeaders, parseJson } from "./apiClient";

export interface SitePageSection {
  heading?: string;
  paragraphs: string[];
  list?: string[];
}

export interface SitePageDto {
  slug: string;
  title: string;
  description: string;
  sections: SitePageSection[];
  isPublished: boolean;
  updatedAt: string;
}

export async function fetchPublicSitePage(slug: string) {
  const res = await apiFetch(`/api/pages/${encodeURIComponent(slug)}`);
  return parseJson<SitePageDto>(res);
}

function editorFetch(token: string, path: string, init?: RequestInit) {
  return apiFetch(path, {
    ...init,
    headers: { ...authHeaders(token), ...(init?.headers ?? {}) },
  });
}

export async function fetchEditorSitePages(token: string) {
  const res = await editorFetch(token, "/api/editor/site-pages");
  return parseJson<SitePageDto[]>(res);
}

export async function fetchEditorSitePage(token: string, slug: string) {
  const res = await editorFetch(token, `/api/editor/site-pages/${encodeURIComponent(slug)}`);
  return parseJson<SitePageDto>(res);
}

export async function saveEditorSitePage(
  token: string,
  slug: string,
  data: {
    title: string;
    description: string;
    sections: SitePageSection[];
    isPublished?: boolean;
  }
) {
  const res = await editorFetch(token, `/api/editor/site-pages/${encodeURIComponent(slug)}`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  });
  return parseJson<SitePageDto>(res);
}
