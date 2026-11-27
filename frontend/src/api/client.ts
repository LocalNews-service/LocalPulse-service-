import { API_BASE_URL, REQUEST_TIMEOUT_MS } from "@/lib/config";

export class ApiError extends Error {
  readonly code: string;
  readonly details?: { field: string; message: string }[];
  readonly status: number;

  constructor(
    message: string,
    code: string,
    status = 0,
    details?: { field: string; message: string }[],
  ) {
    super(message);
    this.name = "ApiError";
    this.code = code;
    this.status = status;
    this.details = details;
  }
}

export interface RequestOptions extends Omit<RequestInit, "body"> {
  body?: unknown;
  query?: Record<string, unknown>;
  token?: string | null;
  timeoutMs?: number;
  keepalive?: boolean;
}

function buildUrl(path: string, query?: Record<string, unknown>): string {
  const base = path.startsWith("http") ? path : `${API_BASE_URL}${path}`;
  if (!query) return base;

  const params = new URLSearchParams();
  for (const [key, value] of Object.entries(query)) {
    if (value === undefined || value === null || value === "") continue;
    params.set(key, String(value));
  }
  const search = params.toString();
  return search ? `${base}?${search}` : base;
}

export async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const { body, query, token, timeoutMs = REQUEST_TIMEOUT_MS, headers, ...rest } = options;
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), timeoutMs);

  const requestHeaders: Record<string, string> = {
    Accept: "application/json",
    ...(body === undefined ? {} : { "Content-Type": "application/json" }),
    ...((headers as Record<string, string> | undefined) ?? {}),
  };

  if (token) {
    requestHeaders.Authorization = `Bearer ${token}`;
  }

  try {
    const response = await fetch(buildUrl(path, query), {
      ...rest,
      credentials: rest.credentials ?? "include",
      headers: requestHeaders,
      body: body === undefined ? undefined : JSON.stringify(body),
      signal: controller.signal,
    });

    const payload = (await response.json().catch(() => ({}))) as Record<string, unknown>;

    if (!response.ok) {
      const details = payload.details as { field: string; message: string }[] | undefined;
      throw new ApiError(
        (payload.error as string | undefined) ?? details?.[0]?.message ?? "Żądanie nie powiodło się",
        (payload.code as string | undefined) ?? "REQUEST_FAILED",
        response.status,
        details,
      );
    }

    return payload as T;
  } catch (error) {
    if (error instanceof ApiError) throw error;
    if (error instanceof DOMException && error.name === "AbortError") {
      throw new ApiError("Serwer nie odpowiada. Sprawdź, czy API jest uruchomione.", "TIMEOUT");
    }
    throw new ApiError("Brak połączenia z serwerem. Sprawdź, czy API jest uruchomione.", "NETWORK_ERROR");
  } finally {
    clearTimeout(timeout);
  }
}
