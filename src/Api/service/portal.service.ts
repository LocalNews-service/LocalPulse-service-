import { apiFetch, authHeaders, parseJson } from "./apiClient";

export interface PortalBlockDto {
  id: string;
  position: "left" | "right";
  type: string;
  title: string | null;
  label: string;
  href: string | null;
  iconKey: string | null;
  payload: Record<string, unknown> | null;
  sortOrder: number;
  isActive: boolean;
}

export interface NotificationConfigDto {
  title: string;
  subtitle: string;
  instructionImageUrl: string | null;
  fabEnabled: boolean;
}

export async function fetchPortalBlocks() {
  const res = await apiFetch("/api/portal/blocks");
  return parseJson<PortalBlockDto[]>(res);
}

export async function fetchNotificationConfig() {
  const res = await apiFetch("/api/portal/notification-config");
  return parseJson<NotificationConfigDto>(res);
}

function editorFetch(token: string, path: string, init?: RequestInit) {
  return apiFetch(path, {
    ...init,
    headers: { ...authHeaders(token), ...(init?.headers ?? {}) },
  });
}

export async function fetchEditorPortalBlocks(token: string) {
  const res = await editorFetch(token, "/api/editor/portal/blocks");
  return parseJson<PortalBlockDto[]>(res);
}

export async function createPortalBlock(
  token: string,
  data: Omit<PortalBlockDto, "id" | "isActive"> & { isActive?: boolean }
) {
  const res = await editorFetch(token, "/api/editor/portal/blocks", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  });
  return parseJson<PortalBlockDto>(res);
}

export async function updatePortalBlock(
  token: string,
  id: string,
  data: Partial<PortalBlockDto>
) {
  const res = await editorFetch(token, `/api/editor/portal/blocks/${id}`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  });
  return parseJson<PortalBlockDto>(res);
}

export async function deletePortalBlock(token: string, id: string) {
  const res = await editorFetch(token, `/api/editor/portal/blocks/${id}`, {
    method: "DELETE",
  });
  return parseJson<{ ok: boolean }>(res);
}

export async function fetchEditorNotificationConfig(token: string) {
  const res = await editorFetch(token, "/api/editor/portal/notification-config");
  return parseJson<NotificationConfigDto>(res);
}

export async function updateEditorNotificationConfig(
  token: string,
  data: Partial<NotificationConfigDto>
) {
  const res = await editorFetch(token, "/api/editor/portal/notification-config", {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  });
  return parseJson<NotificationConfigDto>(res);
}
