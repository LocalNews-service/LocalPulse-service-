export const API_BASE_URL = import.meta.env.VITE_API_BASE_URL ?? "/api";

export const AUTH0_CONFIG = {
  domain: import.meta.env.VITE_AUTH0_DOMAIN ?? "",
  clientId: import.meta.env.VITE_AUTH0_CLIENT_ID ?? "",
  audience: import.meta.env.VITE_AUTH0_AUDIENCE ?? "",
  redirectUri: typeof window === "undefined" ? "" : window.location.origin,
};

export const isAuth0Configured = Boolean(
  AUTH0_CONFIG.domain && AUTH0_CONFIG.clientId && !AUTH0_CONFIG.domain.includes("YOUR_AUTH0"),
);

export const ADMIN_EMAILS: string[] = [];

export const BILGORAJ_BOUNDS: [[number, number], [number, number]] = [
  [50.32, 22.4],
  [50.75, 23.1],
];

export const BILGORAJ_CENTER: [number, number] = [50.54, 22.72];
export const BILGORAJ_ZOOM = 11;
export const MIN_MAP_ZOOM = 10;

export const MAX_SUBMISSION_IMAGES = 5;
export const MIN_SUBMISSION_IMAGES = 2;
export const MAX_MARKETPLACE_IMAGES = 10;
export const REQUEST_TIMEOUT_MS = 8000;
