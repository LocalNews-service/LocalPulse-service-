import { apiFetch, authHeaders, parseJson } from "./apiClient";

export interface ClassifiedDto {
  id: string;
  title: string;
  description: string;
  category: string;
  price?: string | null;
  location: string;
  contactPhone?: string | null;
  contactEmail?: string | null;
  isFeatured: boolean;
  status: string;
  statusCode: string;
  rejectionNote?: string;
  createdAt: string;
  user?: { id: string; name: string; email: string };
}

export async function fetchPublicClassifieds(featured?: boolean) {
  const q = featured ? "?featured=1" : "";
  const res = await apiFetch(`/api/classifieds${q}`);
  return parseJson<ClassifiedDto[]>(res);
}

export async function fetchMyClassifieds(token: string) {
  const res = await apiFetch("/api/classifieds/mine", {
    headers: authHeaders(token),
  });
  return parseJson<ClassifiedDto[]>(res);
}

export async function createClassified(
  token: string,
  data: {
    title: string;
    description: string;
    category: string;
    price?: string;
    location: string;
    contactPhone?: string;
    contactEmail?: string;
  }
) {
  const res = await apiFetch("/api/classifieds", {
    method: "POST",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify(data),
  });
  return parseJson<ClassifiedDto>(res);
}

function editorFetch(token: string, path: string, init?: RequestInit) {
  return apiFetch(path, {
    ...init,
    headers: { ...authHeaders(token), ...(init?.headers ?? {}) },
  });
}

export async function fetchEditorClassifieds(token: string, status?: string) {
  const q = status ? `?status=${encodeURIComponent(status)}` : "";
  const res = await editorFetch(token, `/api/editor/classifieds${q}`);
  return parseJson<ClassifiedDto[]>(res);
}

export async function reviewClassified(
  token: string,
  id: string,
  body: { action: "approve" | "reject"; rejectionNote?: string }
) {
  const res = await editorFetch(token, `/api/editor/classifieds/${id}/review`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  return parseJson<ClassifiedDto>(res);
}
