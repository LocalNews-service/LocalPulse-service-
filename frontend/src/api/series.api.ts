import { request } from "./client";

export type MediaKind = "VIDEO" | "AUDIO";

export interface SeriesEpisode {
  id: string;
  slug: string;
  title: string;
  summary: string;
  mediaUrl: string;
  mediaKind: MediaKind;
  mediaDuration: number;
  publishedAt: string;
}

export interface Series {
  id: string;
  slug: string;
  title: string;
  description: string;
  kind: MediaKind;
  coverUrl?: string | null;
  feedUrl?: string | null;
  isActive: boolean;
  episodeCount: number;
  subscribers: number;
  subscribed: boolean;
  createdAt: string;
}

export interface SeriesDetail extends Series {
  episodes: SeriesEpisode[];
}

export interface PersonalFeed {
  categories: string[];
  categorySlugs: string[];
  data: {
    slug: string;
    title: string;
    summary: string;
    category: string;
    categorySlug: string;
    author: string;
    imageUrl: string;
    publishedAt: string;
  }[];
  personalized: boolean;
}

export function fetchSeries(): Promise<Series[]> {
  return request<Series[]>("/series");
}

export function fetchSeriesDetail(slug: string): Promise<SeriesDetail> {
  return request<SeriesDetail>(`/series/${encodeURIComponent(slug)}`);
}

export function subscribeSeries(token: string, slug: string, email?: string): Promise<{ subscribed: boolean; subscribers: number }> {
  return request<{ subscribed: boolean; subscribers: number }>(
    `/series/${encodeURIComponent(slug)}/subscribe`,
    { method: "POST", body: { email }, token },
  );
}

export function unsubscribeSeries(
  token: string,
  slug: string,
): Promise<{ subscribed: boolean; subscribers: number }> {
  return request<{ subscribed: boolean; subscribers: number }>(
    `/series/${encodeURIComponent(slug)}/subscribe`,
    { method: "DELETE", token },
  );
}

export function trackCategory(category: string, visitorId: string): Promise<void> {
  return request<void>("/personalization/track", { method: "POST", body: { category, visitorId } });
}

export function fetchPersonalFeed(visitorId: string): Promise<PersonalFeed> {
  return request<PersonalFeed>("/personalization/feed", { query: { visitorId } });
}

export function resetPersonalization(visitorId: string): Promise<void> {
  return request<void>("/personalization", { method: "DELETE", query: { visitorId } });
}
