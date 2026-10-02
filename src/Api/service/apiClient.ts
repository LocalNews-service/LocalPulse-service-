export class AuthApiError extends Error {
  code: string;
  details?: { field: string; message: string }[];

  constructor(
    message: string,
    code: string,
    details?: { field: string; message: string }[]
  ) {
    super(message);
    this.name = "AuthApiError";
    this.code = code;
    this.details = details;
  }
}

const DEFAULT_TIMEOUT_MS = 8_000;

export async function apiFetch(
  path: string,
  init?: RequestInit & { timeoutMs?: number }
) {
  const { timeoutMs = DEFAULT_TIMEOUT_MS, ...fetchInit } = init ?? {};
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), timeoutMs);

  try {
    return await fetch(path, {
      ...fetchInit,
      signal: controller.signal,
    });
  } catch (err) {
    if (err instanceof Error && err.name === "AbortError") {
      throw new AuthApiError(
        "Serwer nie odpowiada. Sprawdź czy API działa (npm run dev).",
        "TIMEOUT"
      );
    }
    throw new AuthApiError(
      "Brak połączenia z serwerem. Uruchom: npm run dev",
      "NETWORK_ERROR"
    );
  } finally {
    clearTimeout(timeout);
  }
}

export async function parseJson<T>(response: Response): Promise<T> {
  const data = await response.json().catch(() => ({}));
  if (!response.ok) {
    throw new AuthApiError(
      data.error ?? "Żądanie nie powiodło się",
      data.code ?? "REQUEST_FAILED",
      data.details
    );
  }
  return data as T;
}

export function authHeaders(token: string | null): HeadersInit {
  const headers: HeadersInit = { "Content-Type": "application/json" };
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }
  return headers;
}
