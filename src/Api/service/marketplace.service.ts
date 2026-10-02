import { apiFetch, authHeaders, parseJson } from "./apiClient";

export type MarketplaceAdType = "SELL" | "BUY" | "COMMUNITY";
export type MarketplaceAdStatus = "ACTIVE" | "RESERVED" | "SOLD" | "HIDDEN";
export type MarketplaceCondition =
  | "NEW"
  | "USED_LIKE_NEW"
  | "USED_GOOD"
  | "USED_FAIR"
  | "DAMAGED"
  | "NOT_APPLICABLE";

export interface MarketplaceCategory {
  id: string;
  name: string;
  icon: string;
  adsCount?: number;
}

export interface MarketplaceUser {
  id: string;
  name: string;
  email: string;
  phone?: string | null;
  avatar?: string | null;
  createdAt?: string;
}

export interface MarketplaceAd {
  id: string;
  title: string;
  description: string;
  price: number;
  isNegotiable: boolean;
  is_negotiable: boolean;
  condition: MarketplaceCondition;
  city: string;
  lat?: number | null;
  lng?: number | null;
  categoryId: string;
  category_id: string;
  subcategory?: string | null;
  userId: string;
  user_id: string;
  type: MarketplaceAdType;
  status: MarketplaceAdStatus;
  videoUrl?: string | null;
  video_url?: string | null;
  pickupPersonal: boolean;
  pickup_personal: boolean;
  shippingAvailable: boolean;
  shipping_available: boolean;
  tags: string[];
  isPromoted: boolean;
  is_promoted: boolean;
  promotedUntil?: string | null;
  promotionPlan?: string | null;
  views: number;
  createdAt: string;
  created_at: string;
  distanceKm?: number;
  category?: MarketplaceCategory | null;
  user?: MarketplaceUser | null;
  images: { id: string; url: string; sortOrder?: number }[];
  _count?: { favorites?: number; messages?: number; reactions?: number; comments?: number; reports?: number };
  comments?: Array<{ id: string; content: string; createdAt: string; user: MarketplaceUser | null }>;
}

export interface MarketplaceAdInput {
  title: string;
  description: string;
  price: number;
  isNegotiable?: boolean;
  condition?: MarketplaceCondition;
  city: string;
  lat?: number;
  lng?: number;
  categoryId?: string;
  categoryName?: string;
  subcategory?: string;
  type?: MarketplaceAdType;
  videoUrl?: string;
  pickupPersonal?: boolean;
  shippingAvailable?: boolean;
  tags?: string[];
  images?: string[];
  promotionPlan?: string;
  paymentRef?: string;
}

export interface MarketplaceAdFilter {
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

function paramsFromFilter(filter: MarketplaceAdFilter = {}) {
  const params = new URLSearchParams();
  Object.entries(filter).forEach(([key, value]) => {
    if (value !== undefined && value !== "" && value !== false) params.set(key, String(value));
  });
  return params.toString() ? `?${params}` : "";
}

export async function fetchMarketplaceCategories() {
  const res = await apiFetch("/api/marketplace/categories");
  return parseJson<MarketplaceCategory[]>(res);
}

export async function fetchMarketplaceAds(filter?: MarketplaceAdFilter) {
  const res = await apiFetch(`/api/marketplace/ads${paramsFromFilter(filter)}`);
  return parseJson<{ data: MarketplaceAd[]; pagination: { total: number; page: number; limit: number; totalPages: number } }>(res);
}

export async function fetchMyMarketplaceAds(token: string) {
  const res = await apiFetch("/api/marketplace/ads/mine", { headers: authHeaders(token) });
  return parseJson<MarketplaceAd[]>(res);
}

export async function fetchMarketplaceAd(id: string) {
  const res = await apiFetch(`/api/marketplace/ads/${encodeURIComponent(id)}`);
  return parseJson<{ data: MarketplaceAd; similarAds: MarketplaceAd[] }>(res);
}

export async function createMarketplaceAd(token: string, data: MarketplaceAdInput) {
  const res = await apiFetch("/api/marketplace/ads", {
    method: "POST",
    headers: authHeaders(token),
    body: JSON.stringify(data),
  });
  return parseJson<MarketplaceAd>(res);
}

export async function updateMarketplaceAd(token: string, id: string, data: Partial<MarketplaceAdInput> & { status?: MarketplaceAdStatus }) {
  const res = await apiFetch(`/api/marketplace/ads/${encodeURIComponent(id)}`, {
    method: "PUT",
    headers: authHeaders(token),
    body: JSON.stringify(data),
  });
  return parseJson<MarketplaceAd>(res);
}

export async function reserveMarketplaceAd(token: string, id: string) {
  const res = await apiFetch(`/api/marketplace/ads/${encodeURIComponent(id)}/reserve`, {
    method: "POST",
    headers: authHeaders(token),
  });
  return parseJson<MarketplaceAd>(res);
}

export async function promoteMarketplaceAd(token: string, id: string, plan = "VIP_30D") {
  const res = await apiFetch(`/api/marketplace/ads/${encodeURIComponent(id)}/promote`, {
    method: "POST",
    headers: authHeaders(token),
    body: JSON.stringify({ plan }),
  });
  return parseJson<MarketplaceAd>(res);
}

export async function fetchMarketplaceFavorites(token: string) {
  const res = await apiFetch("/api/marketplace/favorites", { headers: authHeaders(token) });
  return parseJson<MarketplaceAd[]>(res);
}

export async function toggleMarketplaceFavorite(token: string, id: string) {
  const res = await apiFetch(`/api/marketplace/ads/${encodeURIComponent(id)}/favorite`, {
    method: "POST",
    headers: authHeaders(token),
  });
  return parseJson<{ isFavorite: boolean }>(res);
}

export async function reactMarketplaceAd(token: string, id: string, type = "LIKE") {
  const res = await apiFetch(`/api/marketplace/ads/${encodeURIComponent(id)}/reactions`, {
    method: "POST",
    headers: authHeaders(token),
    body: JSON.stringify({ type }),
  });
  return parseJson<{ id: string; type: string }>(res);
}

export async function commentMarketplaceAd(token: string, id: string, content: string) {
  const res = await apiFetch(`/api/marketplace/ads/${encodeURIComponent(id)}/comments`, {
    method: "POST",
    headers: authHeaders(token),
    body: JSON.stringify({ content }),
  });
  return parseJson<{ id: string; content: string; createdAt: string; user: MarketplaceUser | null }>(res);
}

export async function sendMarketplaceMessage(token: string, data: { receiverId?: string; adId?: string; message: string; imageUrl?: string }) {
  const res = await apiFetch("/api/marketplace/messages", {
    method: "POST",
    headers: authHeaders(token),
    body: JSON.stringify(data),
  });
  return parseJson<{ id: string }>(res);
}

export async function fetchMarketplaceConversations(token: string) {
  const res = await apiFetch("/api/marketplace/messages/conversations", { headers: authHeaders(token) });
  return parseJson<Array<{ user: MarketplaceUser; lastMessage: string; createdAt: string; ad?: MarketplaceAd | null }>>(res);
}

export async function fetchMarketplaceMessages(token: string, userId: string) {
  const res = await apiFetch(`/api/marketplace/messages/${encodeURIComponent(userId)}`, { headers: authHeaders(token) });
  return parseJson<Array<{ id: string; message: string; createdAt: string; sender: MarketplaceUser; receiver: MarketplaceUser; adId?: string }>>(res);
}

export async function fetchSellerReviews(sellerId: string) {
  const res = await apiFetch(`/api/marketplace/reviews/seller/${encodeURIComponent(sellerId)}`);
  return parseJson<{ average: number; data: Array<{ id: string; rating: number; comment?: string; createdAt: string; reviewer: MarketplaceUser | null }> }>(res);
}

export async function createSellerReview(token: string, sellerId: string, rating: number, comment?: string) {
  const res = await apiFetch("/api/marketplace/reviews", {
    method: "POST",
    headers: authHeaders(token),
    body: JSON.stringify({ sellerId, rating, comment }),
  });
  return parseJson<{ id: string }>(res);
}

export async function reportMarketplaceAd(token: string, adId: string, reason: string, note?: string) {
  const res = await apiFetch("/api/marketplace/reports", {
    method: "POST",
    headers: authHeaders(token),
    body: JSON.stringify({ adId, reason, note }),
  });
  return parseJson<{ id: string; status: string }>(res);
}
