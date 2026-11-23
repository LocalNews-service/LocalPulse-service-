import { request } from "./client";
import type { BusinessListing } from "@/types";

export interface BusinessPayload {
  name: string;
  description: string;
  category: string;
  address: string;
  phone?: string;
  email?: string;
  website?: string;
}

export function createBusiness(token: string, payload: BusinessPayload): Promise<BusinessListing> {
  return request<BusinessListing>("/businesses", { method: "POST", body: payload, token });
}

export function fetchMyBusinesses(token: string): Promise<BusinessListing[]> {
  return request<BusinessListing[]>("/businesses/mine", { token });
}

export function fetchPublicBusinesses(promoted = false): Promise<BusinessListing[]> {
  return request<BusinessListing[]>("/businesses", { query: promoted ? { promoted: "1" } : undefined });
}

export function fetchEditorBusinesses(token: string, status?: string): Promise<BusinessListing[]> {
  return request<BusinessListing[]>("/editor/businesses", { token, query: { status } });
}

export function reviewBusiness(
  token: string,
  id: string,
  action: "approve" | "reject",
  rejectionNote?: string,
): Promise<BusinessListing> {
  return request<BusinessListing>(`/editor/businesses/${encodeURIComponent(id)}/review`, {
    method: "POST",
    body: { action, rejectionNote },
    token,
  });
}

export function patchBusiness(
  token: string,
  id: string,
  payload: { isPromoted?: boolean },
): Promise<BusinessListing> {
  return request<BusinessListing>(`/editor/businesses/${encodeURIComponent(id)}`, {
    method: "PATCH",
    body: payload,
    token,
  });
}
