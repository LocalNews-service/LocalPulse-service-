import { request } from "./client";
import type {
  ContentAuthorPage,
  ContentComment,
  ContentCommunity,
  ContentReactionSummary,
  ContentTag,
  ContentTagPage,
  PostAuthor,
} from "@/types";

export function fetchAuthor(slug: string): Promise<ContentAuthorPage> {
  return request<ContentAuthorPage>(`/authors/${encodeURIComponent(slug)}`);
}

export function fetchAuthorOfPost(slug: string): Promise<PostAuthor> {
  return request<PostAuthor>(`/posts/${encodeURIComponent(slug)}/author`);
}

export function fetchTags(limit?: number): Promise<ContentTag[]> {
  return request<ContentTag[]>("/tags", { query: { limit } });
}

export function fetchTag(slug: string): Promise<ContentTagPage> {
  return request<ContentTagPage>(`/tags/${encodeURIComponent(slug)}`);
}

export function fetchPostCommunity(slug: string, token?: string | null): Promise<ContentCommunity> {
  return request<ContentCommunity>(`/posts/${encodeURIComponent(slug)}/community`, { token });
}

export function commentPost(token: string, slug: string, content: string): Promise<ContentComment> {
  return request<ContentComment>(`/posts/${encodeURIComponent(slug)}/comments`, {
    method: "POST",
    body: { content },
    token,
  });
}

export function reactToPost(
  token: string,
  slug: string,
  type: string,
): Promise<ContentReactionSummary> {
  return request<ContentReactionSummary>(`/posts/${encodeURIComponent(slug)}/reactions`, {
    method: "POST",
    body: { type },
    token,
  });
}

export function saveAuthorProfile(
  token: string,
  payload: { displayName: string; bio: string; role?: string; avatarUrl?: string | null },
): Promise<PostAuthor> {
  return request<PostAuthor>("/editor/authors/me", { method: "PUT", body: payload, token });
}

export function savePostTags(token: string, slug: string, tags: string[]): Promise<ContentTag[]> {
  return request<ContentTag[]>(`/editor/posts/${encodeURIComponent(slug)}/tags`, {
    method: "PUT",
    body: { tags },
    token,
  });
}
