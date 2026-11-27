const USER_CMS_BASE = "/user";
const EDITOR_CMS_BASE = "/editor";
const LOGIN_PATH = "/login";

export const AUTH_STORAGE_KEYS = {
  user: "lp_user",
  token: "lp_token",
  legacyUser: "user",
} as const;

export const API_SESSION_TOKEN_PATTERN = /^lp_[a-f0-9]{32}$/i;

export function isApiSessionToken(token: string | null | undefined): boolean {
  if (!token) return false;
  return API_SESSION_TOKEN_PATTERN.test(token);
}

export function isSafeRedirect(path: string): boolean {
  if (!path.startsWith("/") || path.startsWith("//")) return false;
  if (path.startsWith("/login")) return false;
  return true;
}

/** Where a signed in user lands: the page they were stopped at, else the panel. */
export function getPostLoginPath(role: "user" | "editor", redirectParam?: string | null): string {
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

export function getEditorLoginUrl(redirect?: string | null): string {
  return getLoginUrl({
    mode: "login",
    editor: true,
    redirect: redirect && isSafeRedirect(redirect) ? redirect : undefined,
  });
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

export function isCmsRoute(path: string): boolean {
  return (
    path === "/user" ||
    path.startsWith("/user/") ||
    path === "/editor" ||
    path.startsWith("/editor/") ||
    path.startsWith("/usercms") ||
    path.startsWith("/editorcms")
  );
}

export { USER_CMS_BASE, EDITOR_CMS_BASE, LOGIN_PATH };
