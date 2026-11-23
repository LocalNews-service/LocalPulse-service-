import { request } from "./client";
import type { AppNotification, NotificationList } from "@/types";

export function fetchNotifications(
  token: string,
  params?: { unreadOnly?: boolean; limit?: number },
): Promise<NotificationList> {
  const query = new URLSearchParams();
  if (params?.unreadOnly) query.set("unreadOnly", "1");
  if (params?.limit) query.set("limit", String(params.limit));
  const suffix = query.toString() ? `?${query}` : "";
  return request<NotificationList>(`/notifications${suffix}`, { token });
}

export function markNotificationRead(token: string, id: string): Promise<AppNotification> {
  return request<AppNotification>(`/notifications/${encodeURIComponent(id)}/read`, {
    method: "PATCH",
    token,
  });
}

export function markAllNotificationsRead(token: string): Promise<{ ok: boolean }> {
  return request<{ ok: boolean }>("/notifications/read-all", { method: "PATCH", token });
}
