import { request } from "./client";
import type {
  AuthUser,
  Category,
  EditorOverview,
  EditorSettings,
  Post,
  Severity,
  Submission,
  TimelineEntry,
} from "@/types";

export interface EditorUser extends AuthUser {
  submissionsCount: number;
  recentSubmissions: Submission[];
}

export interface PostPayload {
  title: string;
  summary: string;
  content: string;
  categoryId: string;
  severity: Severity;
  location: string;
  lat: number;
  lng: number;
  imageUrl?: string;
  isBreaking?: boolean;
  isLive?: boolean;
  submissionId?: string;
  localitySlugs?: string[];
  timeline?: TimelineEntry[];
}

export interface SubmissionDraft {
  submission: Submission;
  suggestedPost: PostPayload;
}

export function fetchEditorOverview(token: string): Promise<EditorOverview> {
  return request<EditorOverview>("/editor/overview", { token });
}

export function fetchEditorSubmissions(token: string, status?: string): Promise<Submission[]> {
  return request<Submission[]>("/editor/submissions", { token, query: { status } });
}

export function reviewSubmission(
  token: string,
  id: string,
  action: "approve" | "reject",
  rejectionNote?: string,
): Promise<Submission> {
  return request<Submission>(`/editor/submissions/${encodeURIComponent(id)}/review`, {
    method: "POST",
    body: { action, rejectionNote },
    token,
  });
}

export function fetchSubmissionDraft(token: string, id: string): Promise<SubmissionDraft> {
  return request<SubmissionDraft>(`/editor/submissions/${encodeURIComponent(id)}/post-draft`, {
    token,
  });
}

export function fetchEditorUsers(token: string): Promise<EditorUser[]> {
  return request<EditorUser[]>("/editor/users", { token });
}

export function fetchEditorPosts(token: string, category?: string): Promise<Post[]> {
  return request<Post[]>("/editor/posts", { token, query: { category } });
}

export function createPost(token: string, payload: PostPayload): Promise<Post> {
  return request<Post>("/editor/posts", { method: "POST", body: payload, token });
}

export function fetchEditorSettings(token: string): Promise<EditorSettings> {
  return request<EditorSettings>("/editor/settings", { token });
}

export function updateEditorSettings(
  token: string,
  payload: Partial<Pick<EditorSettings, "displayName" | "notifyOnSubmission" | "defaultCategoryId" | "emailSignature">>,
): Promise<EditorSettings> {
  return request<EditorSettings>("/editor/settings", { method: "PATCH", body: payload, token });
}

export function fetchEditorCategories(token: string): Promise<Category[]> {
  return request<Category[]>("/categories", { token });
}
