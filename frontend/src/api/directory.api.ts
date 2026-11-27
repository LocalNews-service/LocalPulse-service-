import { request } from "./client";

export type BusinessCategory = string;

export interface WeekdayHours {
  open: string;
  close: string;
  closed: boolean;
}

export interface WeekOpeningHours {
  monday: WeekdayHours;
  tuesday: WeekdayHours;
  wednesday: WeekdayHours;
  thursday: WeekdayHours;
  friday: WeekdayHours;
  saturday: WeekdayHours;
  sunday: WeekdayHours;
}

export interface BusinessRating {
  average: number;
  count: number;
  mine: number;
}

export interface BusinessReview {
  id: string;
  rating: number;
  content: string;
  createdAt: string;
  user?: { id: string; name?: string | null } | null;
}

export interface DirectoryBusiness {
  id: string;
  slug: string;
  name: string;
  description: string;
  category: string;
  address: string;
  city: string;
  phone?: string | null;
  email?: string | null;
  website?: string | null;
  lat?: number | null;
  lng?: number | null;
  openingHours?: WeekOpeningHours | null;
  isOpenNow: boolean;
  isPromoted: boolean;
  rating: BusinessRating;
}

export interface DirectoryBusinessDetail extends DirectoryBusiness {
  reviews: BusinessReview[];
}

export interface DirectoryCategory {
  value: string;
  label: string;
  count: number;
}

export interface DirectoryCity {
  city: string;
  count: number;
  lat: number;
  lng: number;
}

export interface DirectoryMap {
  cities: DirectoryCity[];
  total: number;
}

export interface DirectoryFilters {
  q?: string;
  category?: string;
  city?: string;
  page?: number;
  limit?: number;
}

export interface DirectoryPage {
  data: DirectoryBusiness[];
  pagination: { total: number; page: number; limit: number; totalPages: number };
}

export function fetchDirectory(filters: DirectoryFilters = {}): Promise<DirectoryPage> {
  return request<DirectoryPage>("/businesses", { query: { ...filters } });
}

export function fetchBusiness(slug: string): Promise<DirectoryBusinessDetail> {
  return request<DirectoryBusinessDetail>(`/businesses/${encodeURIComponent(slug)}`);
}

export function fetchDirectoryCategories(): Promise<DirectoryCategory[]> {
  return request<DirectoryCategory[]>("/businesses/categories");
}

export function fetchDirectoryMap(): Promise<DirectoryMap> {
  return request<DirectoryMap>("/businesses/map");
}

export function rateBusiness(
  token: string,
  slug: string,
  rating: number,
  content: string,
): Promise<BusinessRating> {
  return request<BusinessRating>(`/businesses/${encodeURIComponent(slug)}/reviews`, {
    method: "POST",
    body: { rating, content },
    token,
  });
}
