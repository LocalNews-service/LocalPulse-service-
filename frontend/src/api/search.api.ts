import { request } from "./client";

export interface SearchHit {
  id: string;
  type: "post" | "ad" | "business";
  title: string;
  subtitle: string;
  description: string;
  imageUrl?: string;
  url: string;
  city?: string;
  price?: string;
  createdAt?: string;
}

export interface SearchResult {
  query: string;
  total: number;
  posts: SearchHit[];
  ads: SearchHit[];
  businesses: SearchHit[];
  cities: string[];
}

export function searchAll(phrase: string): Promise<SearchResult> {
  return request<SearchResult>("/search", { query: { q: phrase } });
}

export function searchSuggest(phrase: string): Promise<string[]> {
  return request<string[]>("/search/suggest", { query: { q: phrase } });
}
