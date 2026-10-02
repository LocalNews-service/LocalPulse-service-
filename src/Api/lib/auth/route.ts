/**
 * Konwencja ścieżek API auth (implementacja: server/routes/auth.mjs).
 * Front wywołuje przez auth.service.ts → proxy Vite → serwer na porcie 3001.
 */
export const AUTH_ROUTES = {
  register: "/api/auth/register",
  login: "/api/auth/login",
  me: "/api/auth/me",
} as const;
