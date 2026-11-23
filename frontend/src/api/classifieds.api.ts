import { request } from "./client";
import type { Classified } from "@/types";

export interface ClassifiedPayload {
  title: string;
  description: string;
  category: string;
  price?: string;
  location: string;
  contactPhone?: string;
  contactEmail?: string;
}

export function createClassified(token: string, payload: ClassifiedPayload): Promise<Classified> {
  return request<Classified>("/classifieds", { method: "POST", body: payload, token });
}

export function fetchMyClassifieds(token: string): Promise<Classified[]> {
  return request<Classified[]>("/classifieds/mine", { token });
}

export function fetchPublicClassifieds(featured = false): Promise<Classified[]> {
  return request<Classified[]>("/classifieds", { query: featured ? { featured: "1" } : undefined });
}

export function fetchEditorClassifieds(token: string, status?: string): Promise<Classified[]> {
  return request<Classified[]>("/editor/classifieds", { token, query: { status } });
}

export function reviewClassified(
  token: string,
  id: string,
  action: "approve" | "reject",
  rejectionNote?: string,
): Promise<Classified> {
  return request<Classified>(`/editor/classifieds/${encodeURIComponent(id)}/review`, {
    method: "POST",
    body: { action, rejectionNote },
    token,
  });
}

export function patchClassified(
  token: string,
  id: string,
  payload: { isFeatured?: boolean },
): Promise<Classified> {
  return request<Classified>(`/editor/classifieds/${encodeURIComponent(id)}`, {
    method: "PATCH",
    body: payload,
    token,
  });
}
