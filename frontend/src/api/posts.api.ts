import { request } from "./client";
import type { Category, Locality, Post } from "@/types";

export function fetchCategories(): Promise<Category[]> {
  return request<Category[]>("/categories");
}

export function fetchLocalities(): Promise<Locality[]> {
  return request<Locality[]>("/localities");
}

export function fetchLocality(slug: string): Promise<Locality> {
  return request<Locality>(`/localities/${encodeURIComponent(slug)}`);
}

export function fetchPosts(filter?: { category?: string; locality?: string }): Promise<Post[]> {
  return request<Post[]>("/posts", { query: filter });
}

/** Every published article with coordinates, for the national map. */
export function fetchMapPosts(): Promise<Post[]> {
  return request<Post[]>("/posts/map");
}

export function fetchPost(slug: string): Promise<Post> {
  return request<Post>(`/posts/${encodeURIComponent(slug)}`);
}

export function fetchRelated(slug: string): Promise<Post[]> {
  return request<Post[]>(`/posts/${slug}/related`);
}

export function fetchTrending(): Promise<Post[]> {
  return request<Post[]>("/incidents/trending");
}

export function searchPosts(query: string): Promise<Post[]> {
  return request<Post[]>(`/incidents/search?q=${encodeURIComponent(query)}`);
}
