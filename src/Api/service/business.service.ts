import { apiFetch, authHeaders, parseJson } from "./apiClient";

export interface BusinessDto {
  id: string;
  name: string;
  description: string;
  category: string;
  address: string;
  phone?: string | null;
  email?: string | null;
  website?: string | null;
  isPromoted: boolean;
  status: string;
  statusCode: string;
  rejectionNote?: string;
  createdAt: string;
  user?: { id: string; name: string; email: string };
}

export async function fetchPublicBusinesses(promoted?: boolean) {
  const q = promoted ? "?promoted=1" : "";
  const res = await apiFetch(`/api/businesses${q}`);
  return parseJson<BusinessDto[]>(res);
}

export async function fetchMyBusinesses(token: string) {
  const res = await apiFetch("/api/businesses/mine", {
    headers: authHeaders(token),
  });
  return parseJson<BusinessDto[]>(res);
}

export async function createBusiness(
  token: string,
  data: {
    name: string;
    description: string;
    category: string;
    address: string;
    phone?: string;
    email?: string;
    website?: string;
  }
) {
  const res = await apiFetch("/api/businesses", {
    method: "POST",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify(data),
  });
  return parseJson<BusinessDto>(res);
}

function editorFetch(token: string, path: string, init?: RequestInit) {
  return apiFetch(path, {
    ...init,
    headers: { ...authHeaders(token), ...(init?.headers ?? {}) },
  });
}

export async function fetchEditorBusinesses(token: string, status?: string) {
  const q = status ? `?status=${encodeURIComponent(status)}` : "";
  const res = await editorFetch(token, `/api/editor/businesses${q}`);
  return parseJson<BusinessDto[]>(res);
}

export async function reviewBusiness(
  token: string,
  id: string,
  body: { action: "approve" | "reject"; rejectionNote?: string }
) {
  const res = await editorFetch(token, `/api/editor/businesses/${id}/review`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  return parseJson<BusinessDto>(res);
}
