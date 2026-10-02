const USER_CMS_BASE = "/user";
const EDITOR_CMS_BASE = "/editor";
const LOGIN_PATH = "/login";

export const AUTH_STORAGE_KEYS = {
  user: "lp_user",
  token: "lp_token",
  /** @deprecated migracja ze starego klucza */
  legacyUser: "user",
} as const;

/** Token wydany przez serwer auth (lp_ + 32 znaki hex). */
export function isApiSessionToken(token: string | null | undefined): boolean {
  if (!token) return false;
  return /^lp_[a-f0-9]{32}$/i.test(token);
}

export function getPostLoginPath(
  role: "user" | "editor",
  redirectParam?: string | null
): string {
  if (redirectParam && isSafeRedirect(redirectParam)) {
    return redirectParam;
  }
  return role === "editor" ? EDITOR_CMS_BASE : USER_CMS_BASE;
}

export function getLoginUrl(options?: {
  mode?: "login" | "register";
  redirect?: string;
  editor?: boolean;
}): string {
  const params = new URLSearchParams();
  params.set("mode", options?.mode ?? "login");
  if (options?.editor) {
    params.set("editor", "1");
  }
  if (options?.redirect && isSafeRedirect(options.redirect)) {
    params.set("redirect", options.redirect);
  }
  return `${LOGIN_PATH}?${params.toString()}`;
}

/** Tylko ścieżki wewnętrzne — bez open redirect */
export function isSafeRedirect(path: string): boolean {
  if (!path.startsWith("/") || path.startsWith("//")) return false;
  if (path.startsWith("/login")) return false;
  return true;
}

export function resolveLegacyCmsPath(path: string): string {
  if (path === "/usercms" || path === "/usercms/") {
    return "/user";
  }
  if (path.startsWith("/usercms/")) {
    return path.replace(/^\/usercms/, "/user");
  }
  if (path === "/editorcms" || path === "/editorcms/") {
    return "/editor";
  }
  if (path.startsWith("/editorcms/")) {
    return path.replace(/^\/editorcms/, "/editor");
  }
  return path;
}
