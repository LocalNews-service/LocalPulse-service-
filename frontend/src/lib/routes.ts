/**
 * Pages the browser must keep working after a reload or a deep link.
 *
 * The SPA history is served by the gateway (Docker) and by the Vite dev server,
 * both of which answer an unknown path with index.html. Two cases still need a
 * fallback: the app opened from a host that serves files without that fallback,
 * and a proxy that strips the /api prefix without keeping the page path.
 */

export const APPLICATION_ROUTES = [
  "/",
  "/login",
  "/register",
  "/red",
  "/szukaj",
  "/ads",
  "/ads/new",
  "/messages",
  "/favorites",
  "/sekcje",
  "/categories",
  "/mapa",
  "/o-nas",
  "/redakcja",
  "/reklama",
  "/kontakt",
  "/polityka-prywatnosci",
  "/regulamin",
  "/ogloszenia",
  "/katalog-firm",
  "/katalog-firm/firmy",
  "/wydarzenia",
  "/wideo",
  "/programy",
  "/dla-ciebie",
  "/zglos",
  "/moje-zgloszenia",
  "/user",
  "/editor",
] as const;

const ROUTE_PATTERNS: RegExp[] = [
  /^\/ads\/[^/]+$/,
  /^\/ads\/[^/]+\/edit$/,
  /^\/messages\/[^/]+$/,
  /^\/artykuly\/[^/]+$/,
  /^\/kategoria\/[^/]+$/,
  /^\/ogloszenia\/[^/]+$/,
  /^\/katalog-firm\/[^/]+$/,
  /^\/firma\/[^/]+$/,
  /^\/programy\/[^/]+$/,
  /^\/wideo\/[^/]+$/,
  /^\/autor\/[^/]+$/,
  /^\/temat\/[^/]+$/,
  /^\/newsletter\/(potwierdz|wypisz)$/,
  /^\/user(\/[^/]+)*$/,
  /^\/editor(\/[^/]+)*$/,
];

/** True for a path the Vue router knows how to show. */
export function isApplicationRoute(path: string): boolean {
  const clean = normalizePath(path);
  if ((APPLICATION_ROUTES as readonly string[]).includes(clean)) return true;
  return ROUTE_PATTERNS.some((pattern) => pattern.test(clean));
}

function normalizePath(path: string): string {
  const [withoutQuery] = path.split(/[?#]/);
  if (withoutQuery.length > 1 && withoutQuery.endsWith("/")) {
    return withoutQuery.slice(0, -1);
  }
  return withoutQuery || "/";
}

/**
 * Builds the address a page should be opened at.
 *
 * @param target  page path, e.g. "/login" or "/ads/42"
 * @param query   extra parameters for that page
 * @param prefix  where the API lives; a proxy strips its last segment from a
 *                request path, so a page served under a prefix lives beside it
 */
export function applicationUrl(
  target: string,
  query: Record<string, string> = {},
  prefix = "/api",
): string {
  const params = new URLSearchParams(query);
  const search = params.toString();
  return `${pageBase(target, prefix)}${search ? `?${search}` : ""}`;
}

function pageBase(target: string, prefix: string): string {
  const segments = prefix.split("/").filter(Boolean);
  const pagePrefix = segments.slice(0, -1).join("/");
  const page = target.startsWith("/") ? target : `/${target}`;
  return `${pagePrefix ? `/${pagePrefix}` : ""}${page}`;
}

/** Where the browser is now, as an application path (no query, no /api). */
export function currentPagePath(location: Pick<Location, "pathname"> = window.location): string {
  const path = location.pathname;
  const withoutAPI = path.replace(/^\/api(?=\/|$)/, "");
  return withoutAPI || "/";
}
