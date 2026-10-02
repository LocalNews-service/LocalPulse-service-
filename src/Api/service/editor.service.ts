import type { Incident } from "@/data/mockData";
import { apiFetch, authHeaders, parseJson } from "./apiClient";
import type { SubmissionDto } from "./submissions.service";

export interface EditorOverview {
  pending: number;
  approved: number;
  published: number;
  users: number;
  posts: number;
  classifiedsPending: number;
  businessPending: number;
}

export interface EditorUserRow {
  id: string;
  email: string;
  name: string;
  role: "user" | "editor";
  submissionsCount: number;
  recentSubmissions: SubmissionDto[];
}

export interface PostDraftInput {
  title: string;
  summary: string;
  content: string;
  categoryId: string;
  severity: "low" | "medium" | "high" | "critical";
  location: string;
  lat: number;
  lng: number;
  imageUrl?: string;
  isBreaking?: boolean;
  isLive?: boolean;
  submissionId?: string;
  localitySlugs?: string[];
  timeline?: { time: string; description: string }[];
}

export interface EditorSettingsDto {
  id: string;
  userId: string;
  displayName: string | null;
  notifyOnSubmission: boolean;
  defaultCategoryId: string | null;
  emailSignature: string | null;
}

function editorFetch(token: string, path: string, init?: RequestInit) {
  return apiFetch(path, {
    ...init,
    headers: { ...authHeaders(token), ...(init?.headers ?? {}) },
  });
}

export async function fetchEditorOverview(token: string) {
  const res = await editorFetch(token, "/api/editor/overview");
  return parseJson<EditorOverview>(res);
}

export async function fetchEditorSubmissions(
  token: string,
  status?: string
) {
  const q = status ? `?status=${encodeURIComponent(status)}` : "";
  const res = await editorFetch(token, `/api/editor/submissions${q}`);
  return parseJson<(SubmissionDto & { user?: { id: string; name: string; email: string } })[]>(
    res
  );
}

export async function reviewSubmission(
  token: string,
  id: string,
  action: "approve" | "reject",
  rejectionNote?: string
) {
  const res = await editorFetch(token, `/api/editor/submissions/${id}/review`, {
    method: "POST",
    body: JSON.stringify({ action, rejectionNote }),
  });
  return parseJson<SubmissionDto>(res);
}

export async function fetchSubmissionPostDraft(token: string, id: string) {
  const res = await editorFetch(token, `/api/editor/submissions/${id}/post-draft`);
  return parseJson<{ submission: SubmissionDto; suggestedPost: PostDraftInput }>(res);
}

export async function fetchEditorUsers(token: string) {
  const res = await editorFetch(token, "/api/editor/users");
  return parseJson<EditorUserRow[]>(res);
}

export async function fetchEditorPosts(token: string, categoryId?: string) {
  const q =
    categoryId && categoryId !== "all"
      ? `?category=${encodeURIComponent(categoryId)}`
      : "";
  const res = await editorFetch(token, `/api/editor/posts${q}`);
  return parseJson<Incident[]>(res);
}

export async function fetchPublicPost(slug: string) {
  const res = await apiFetch(`/api/posts/${encodeURIComponent(slug)}`);
  return parseJson<Incident>(res);
}

export async function publishPost(token: string, data: PostDraftInput) {
  const res = await editorFetch(token, "/api/editor/posts", {
    method: "POST",
    body: JSON.stringify(data),
  });
  return parseJson<Incident>(res);
}

export async function fetchEditorSettings(token: string) {
  const res = await editorFetch(token, "/api/editor/settings");
  return parseJson<EditorSettingsDto>(res);
}

export async function updateEditorSettings(
  token: string,
  data: Partial<EditorSettingsDto>
) {
  const res = await editorFetch(token, "/api/editor/settings", {
    method: "PATCH",
    body: JSON.stringify(data),
  });
  return parseJson<EditorSettingsDto>(res);
}

export async function fetchCategories() {
  const res = await apiFetch("/api/categories");
  return parseJson<{ id: string; slug: string; label: string }[]>(res);
}

export interface PublicPostsFilter {
  category?: string;
  locality?: string;
}

export async function fetchPublicPosts(filter?: PublicPostsFilter | string) {
  const params = new URLSearchParams();
  const f =
    typeof filter === "string"
      ? { category: filter }
      : (filter ?? {});

  if (f.locality) {
    params.set("locality", f.locality);
  } else if (f.category && f.category !== "all") {
    params.set("category", f.category);
  }

  const q = params.toString() ? `?${params}` : "";
  const res = await apiFetch(`/api/posts${q}`);
  return parseJson<Incident[]>(res);
}

export async function fetchLocalities() {
  const res = await apiFetch("/api/localities");
  return parseJson<{ id: string; slug: string; label: string; aliases: string[] }[]>(
    res
  );
}

export async function fetchLocality(slug: string) {
  const res = await apiFetch(`/api/localities/${encodeURIComponent(slug)}`);
  return parseJson<{ id: string; slug: string; label: string; aliases: string[] }>(
    res
  );
}
