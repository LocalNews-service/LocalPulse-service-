import { request } from "./client";

export type NewsletterStatus = "PENDING" | "CONFIRMED" | "UNSUBSCRIBED" | "BOUNCED" | "";

export interface NewsletterSubscribePayload {
  email: string;
  name?: string;
  city?: string;
  topics?: string[];
  consent: boolean;
  source?: string;
}

export interface NewsletterSubscriber {
  id: string;
  email: string;
  name: string;
  city: string;
  topics: string[];
  status: NewsletterStatus;
  createdAt: string;
  confirmedAt?: string;
}

export interface NewsletterAdminList {
  stats: { pending: number; confirmed: number; unsubscribed: number };
  data: NewsletterSubscriber[];
  total: number;
  policyVersion: string;
}

export interface NewsletterAnswer {
  status: string;
  message: string;
}

export function subscribeNewsletter(payload: NewsletterSubscribePayload): Promise<NewsletterAnswer> {
  return request<NewsletterAnswer>("/newsletter/subscribe", { method: "POST", body: payload });
}

export function newsletterStatus(email: string, token?: string | null): Promise<{ email: string; status: NewsletterStatus }> {
  return request<{ email: string; status: NewsletterStatus }>("/newsletter/status", {
    query: { email },
    token,
  });
}

export function fetchNewsletterSubscribers(token: string): Promise<NewsletterAdminList> {
  return request<NewsletterAdminList>("/editor/newsletter", { token });
}

export function removeNewsletterSubscriber(token: string, id: string): Promise<{ ok: boolean }> {
  return request<{ ok: boolean }>(`/editor/newsletter/${encodeURIComponent(id)}`, {
    method: "DELETE",
    token,
  });
}
