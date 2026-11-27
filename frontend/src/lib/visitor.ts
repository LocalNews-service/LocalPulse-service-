export const VISITOR_KEY = "lp_visitor_id";
export const SESSION_KEY = "lp_session_id";

export function visitorId(): string {
  if (typeof localStorage === "undefined") return "";
  const existing = localStorage.getItem(VISITOR_KEY);
  if (existing) return existing;

  const created =
    typeof crypto !== "undefined" && "randomUUID" in crypto
      ? crypto.randomUUID()
      : `v-${Math.random().toString(36).slice(2)}${Date.now().toString(36)}`;
  localStorage.setItem(VISITOR_KEY, created);
  return created;
}

// sessionId is one browsing session: it lives in sessionStorage, so it ends
// with the tab and never follows the reader to another visit.
export function sessionId(): string {
  if (typeof sessionStorage === "undefined") return "";
  const existing = sessionStorage.getItem(SESSION_KEY);
  if (existing) return existing;

  const created =
    typeof crypto !== "undefined" && "randomUUID" in crypto
      ? crypto.randomUUID()
      : `s-${Math.random().toString(36).slice(2)}${Date.now().toString(36)}`;
  sessionStorage.setItem(SESSION_KEY, created);
  return created;
}

export function isConsentGiven(purpose = "analytics"): boolean {
  if (typeof localStorage === "undefined") return false;
  const raw = localStorage.getItem("lp_cookie_consent");
  if (!raw) return false;

  try {
    const parsed = JSON.parse(raw) as { purposes?: Record<string, boolean> };
    return Boolean(parsed.purposes?.[purpose]);
  } catch {
    return false;
  }
}
