export const AUTH0_CONFIG = {
  domain: import.meta.env.VITE_AUTH0_DOMAIN || "YOUR_AUTH0_DOMAIN.auth0.com",
  clientId: import.meta.env.VITE_AUTH0_CLIENT_ID || "YOUR_AUTH0_CLIENT_ID",
  audience: import.meta.env.VITE_AUTH0_AUDIENCE || "https://pulsenews-api.example.com",
  redirectUri: window.location.origin,
};

export const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || "/api";

export const isAuth0Configured = Boolean(
  import.meta.env.VITE_AUTH0_DOMAIN &&
    import.meta.env.VITE_AUTH0_CLIENT_ID &&
    !import.meta.env.VITE_AUTH0_DOMAIN.includes("YOUR_AUTH0")
);

export const ADMIN_EMAILS: string[] = [];
