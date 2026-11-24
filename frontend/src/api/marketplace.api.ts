import { request } from "./client";
import type {
  MarketplaceAd,
  MarketplaceAdDetail,
  MarketplaceAdList,
  MarketplaceAdStatus,
  MarketplaceAdType,
  MarketplaceCategory,
  MarketplaceComment,
  MarketplaceCondition,
  MarketplaceConversation,
  MarketplaceMessage,
  MarketplaceReport,
  MarketplaceReportReason,
  MarketplaceReportStatus,
  MarketplaceSellerReviews,
} from "@/types";

export interface MarketplaceFilter {
  type?: string;
  search?: string;
  category?: string;
  city?: string;
  minPrice?: number;
  maxPrice?: number;
  hasImage?: boolean;
  condition?: string;
  sortBy?: string;
  userLat?: string | number;
  userLng?: string | number;
  radius?: string | number;
  status?: string;
  page?: number;
  limit?: number;
}

export interface MarketplaceAdInput {
  title: string;
  description: string;
  price: number;
  isNegotiable: boolean;
  condition: MarketplaceCondition;
  city: string;
  lat?: number;
  lng?: number;
  categoryId?: string;
  categoryName?: string;
  subcategory?: string;
  type: MarketplaceAdType;
  videoUrl?: string;
  pickupPersonal: boolean;
  shippingAvailable: boolean;
  tags: string[];
  images: string[];
  isPromoted?: boolean;
  promotionPlan?: string;
  status?: MarketplaceAdStatus;
}

function toQuery(filter: MarketplaceFilter): Record<string, unknown> {
  return {
    type: filter.type,
    q: filter.search,
    categoryId: filter.category,
    city: filter.city,
    minPrice: filter.minPrice,
    maxPrice: filter.maxPrice,
    hasImage: filter.hasImage ? "1" : undefined,
    condition: filter.condition,
    sort: filter.sortBy,
    lat: filter.userLat,
    lng: filter.userLng,
    radius: filter.radius,
    status: filter.status,
    page: filter.page,
    limit: filter.limit,
  };
}

export function fetchMarketplaceCategories(): Promise<MarketplaceCategory[]> {
  return request<MarketplaceCategory[]>("/marketplace/categories");
}

export function createMarketplaceCategory(
  token: string,
  payload: { name: string; icon?: string },
): Promise<MarketplaceCategory> {
  return request<MarketplaceCategory>("/editor/marketplace/categories", {
    method: "POST",
    body: payload,
    token,
  });
}

export function fetchMarketplaceAds(filter: MarketplaceFilter = {}): Promise<MarketplaceAdList> {
  return request<MarketplaceAdList>("/marketplace/ads", { query: toQuery(filter) });
}

export function fetchMarketplaceAutocomplete(term: string): Promise<string[]> {
  return request<string[]>("/marketplace/ads/autocomplete", { query: { q: term } });
}

export function fetchMyMarketplaceAds(token: string): Promise<MarketplaceAd[]> {
  return request<MarketplaceAd[]>("/marketplace/ads/mine", { token });
}

export function fetchEditorMarketplaceAds(status?: string): Promise<MarketplaceAdList> {
  return request<MarketplaceAdList>("/editor/marketplace/ads", { query: { status, limit: 60 } });
}

export function fetchMarketplaceAd(id: string): Promise<MarketplaceAdDetail> {
  return request<MarketplaceAdDetail>(`/marketplace/ads/${encodeURIComponent(id)}`);
}

export function registerMarketplaceAdView(id: string): Promise<{ ok: boolean }> {
  return request<{ ok: boolean }>(`/marketplace/ads/${encodeURIComponent(id)}/views`, {
    method: "POST",
  });
}

export function createMarketplaceAd(
  token: string,
  payload: MarketplaceAdInput,
): Promise<MarketplaceAd> {
  return request<MarketplaceAd>("/marketplace/ads", { method: "POST", body: payload, token });
}

export function updateMarketplaceAd(
  token: string,
  id: string,
  payload: Partial<MarketplaceAdInput>,
): Promise<MarketplaceAd> {
  return request<MarketplaceAd>(`/marketplace/ads/${encodeURIComponent(id)}`, {
    method: "PUT",
    body: payload,
    token,
  });
}

export function deleteMarketplaceAd(token: string, id: string): Promise<{ ok: boolean }> {
  return request<{ ok: boolean }>(`/marketplace/ads/${encodeURIComponent(id)}`, {
    method: "DELETE",
    token,
  });
}

export function setMarketplaceAdStatus(
  token: string,
  id: string,
  status: MarketplaceAdStatus,
): Promise<MarketplaceAd> {
  return request<MarketplaceAd>(`/marketplace/ads/${encodeURIComponent(id)}/status`, {
    method: "PATCH",
    body: { status },
    token,
  });
}

export function reserveMarketplaceAd(token: string, id: string): Promise<MarketplaceAd> {
  return request<MarketplaceAd>(`/marketplace/ads/${encodeURIComponent(id)}/reserve`, {
    method: "POST",
    token,
  });
}

export function promoteMarketplaceAd(
  token: string,
  id: string,
  plan = "VIP_30D",
): Promise<MarketplaceAd> {
  return request<MarketplaceAd>(`/marketplace/ads/${encodeURIComponent(id)}/promote`, {
    method: "POST",
    body: { plan },
    token,
  });
}

export function fetchMarketplaceFavorites(token: string): Promise<MarketplaceAd[]> {
  return request<MarketplaceAd[]>("/marketplace/favorites", { token });
}

export function toggleMarketplaceFavorite(
  token: string,
  id: string,
): Promise<{ isFavorite: boolean }> {
  return request<{ isFavorite: boolean }>(
    `/marketplace/ads/${encodeURIComponent(id)}/favorite`,
    { method: "POST", token },
  );
}

export function reactMarketplaceAd(
  token: string,
  id: string,
  type = "LIKE",
): Promise<{ ok: boolean }> {
  return request<{ ok: boolean }>(`/marketplace/ads/${encodeURIComponent(id)}/reactions`, {
    method: "POST",
    body: { type },
    token,
  });
}

export function fetchMarketplaceComments(id: string): Promise<MarketplaceComment[]> {
  return request<MarketplaceComment[]>(`/marketplace/ads/${encodeURIComponent(id)}/comments`);
}

export function commentMarketplaceAd(
  token: string,
  id: string,
  content: string,
): Promise<MarketplaceComment> {
  return request<MarketplaceComment>(`/marketplace/ads/${encodeURIComponent(id)}/comments`, {
    method: "POST",
    body: { content },
    token,
  });
}

export function sendMarketplaceMessage(
  token: string,
  payload: { receiverId?: string; adId?: string; message: string; imageUrl?: string },
): Promise<MarketplaceMessage> {
  return request<MarketplaceMessage>("/marketplace/messages", {
    method: "POST",
    body: payload,
    token,
  });
}

export function fetchMarketplaceConversations(token: string): Promise<MarketplaceConversation[]> {
  return request<MarketplaceConversation[]>("/marketplace/messages/conversations", { token });
}

export function fetchMarketplaceMessages(token: string, userId: string): Promise<MarketplaceMessage[]> {
  return request<MarketplaceMessage[]>(
    `/marketplace/messages/${encodeURIComponent(userId)}`,
    { token },
  );
}

export function fetchSellerReviews(sellerId: string): Promise<MarketplaceSellerReviews> {
  return request<MarketplaceSellerReviews>(
    `/marketplace/reviews/seller/${encodeURIComponent(sellerId)}`,
  );
}

export function createSellerReview(
  token: string,
  sellerId: string,
  rating: number,
  comment?: string,
): Promise<{ id: string }> {
  return request<{ id: string }>("/marketplace/reviews", {
    method: "POST",
    body: { sellerId, rating, comment },
    token,
  });
}

export function reportMarketplaceAd(
  token: string,
  adId: string,
  reason: MarketplaceReportReason,
  note?: string,
): Promise<{ id: string; status: string }> {
  return request<{ id: string; status: string }>("/marketplace/reports", {
    method: "POST",
    body: { adId, reason, note },
    token,
  });
}

export function fetchEditorReports(token: string): Promise<MarketplaceReport[]> {
  return request<MarketplaceReport[]>("/editor/reports", { token });
}

export function updateEditorReport(
  token: string,
  id: string,
  payload: { status: MarketplaceReportStatus; hideAd?: boolean },
): Promise<{ id: string; status: MarketplaceReportStatus }> {
  return request<{ id: string; status: MarketplaceReportStatus }>(
    `/editor/reports/${encodeURIComponent(id)}`,
    { method: "PATCH", body: payload, token },
  );
}

export function followMarketplaceUser(token: string, userId: string): Promise<{ following: boolean }> {
  return request<{ following: boolean }>(`/marketplace/follows/${encodeURIComponent(userId)}`, {
    method: "POST",
    token,
  });
}

export function unfollowMarketplaceUser(
  token: string,
  userId: string,
): Promise<{ following: boolean }> {
  return request<{ following: boolean }>(`/marketplace/follows/${encodeURIComponent(userId)}`, {
    method: "DELETE",
    token,
  });
}
