import { request } from "./client";
import type { NotificationPromptConfig, PortalBlock } from "@/types";

export function fetchPortalBlocks(): Promise<PortalBlock[]> {
  return request<PortalBlock[]>("/portal/blocks");
}

export function fetchNotificationConfig(): Promise<NotificationPromptConfig> {
  return request<NotificationPromptConfig>("/portal/notification-config");
}

export function fetchEditorPortalBlocks(token: string): Promise<PortalBlock[]> {
  return request<PortalBlock[]>("/editor/portal/blocks", { token });
}

export function createPortalBlock(token: string, payload: Partial<PortalBlock>): Promise<PortalBlock> {
  return request<PortalBlock>("/editor/portal/blocks", { method: "POST", body: payload, token });
}

export function updatePortalBlock(
  token: string,
  id: string,
  payload: Partial<PortalBlock>,
): Promise<PortalBlock> {
  return request<PortalBlock>(`/editor/portal/blocks/${encodeURIComponent(id)}`, {
    method: "PATCH",
    body: payload,
    token,
  });
}

export function deletePortalBlock(token: string, id: string): Promise<{ ok: boolean }> {
  return request<{ ok: boolean }>(`/editor/portal/blocks/${encodeURIComponent(id)}`, {
    method: "DELETE",
    token,
  });
}

export function fetchEditorNotificationConfig(token: string): Promise<NotificationPromptConfig> {
  return request<NotificationPromptConfig>("/editor/portal/notification-config", { token });
}

export function updateNotificationConfig(
  token: string,
  payload: Partial<NotificationPromptConfig>,
): Promise<NotificationPromptConfig> {
  return request<NotificationPromptConfig>("/editor/portal/notification-config", {
    method: "PATCH",
    body: payload,
    token,
  });
}
