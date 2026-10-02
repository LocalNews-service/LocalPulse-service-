import { apiFetch, authHeaders, parseJson } from "./apiClient";

export interface NotificationDto {
  id: string;
  type: string;
  title: string;
  message: string;
  link?: string | null;
  isRead: boolean;
  readAt?: string | null;
  createdAt: string;
  actor?: { id: string; name: string; role: string } | null;
  refs: {
    submissionId?: string | null;
    classifiedId?: string | null;
    businessListingId?: string | null;
    postId?: string | null;
  };
}

export interface NotificationsResponse {
  unreadCount: number;
  items: NotificationDto[];
}

export async function fetchNotifications(
  token: string,
  options?: { unreadOnly?: boolean; limit?: number }
) {
  const params = new URLSearchParams();
  if (options?.unreadOnly) params.set("unreadOnly", "1");
  if (options?.limit) params.set("limit", String(options.limit));

  const response = await apiFetch(
    `/api/notifications${params.toString() ? `?${params}` : ""}`,
    { headers: authHeaders(token) }
  );
  return parseJson<NotificationsResponse>(response);
}

export async function markNotificationRead(token: string, id: string) {
  const response = await apiFetch(`/api/notifications/${id}/read`, {
    method: "PATCH",
    headers: authHeaders(token),
  });
  return parseJson<NotificationDto>(response);
}

export async function markAllNotificationsRead(token: string) {
  const response = await apiFetch("/api/notifications/read-all", {
    method: "PATCH",
    headers: authHeaders(token),
  });
  return parseJson<{ ok: true }>(response);
}
