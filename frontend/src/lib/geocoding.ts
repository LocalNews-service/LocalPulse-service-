export interface GeocodingResult {
  lat: number;
  lng: number;
  displayName: string;
  road: string | null;
  houseNumber: string | null;
  village: string | null;
  town: string | null;
  city: string | null;
  county: string | null;
  state: string | null;
  postcode: string | null;
}

interface NominatimAddress {
  house_number?: string;
  road?: string;
  village?: string;
  town?: string;
  city?: string;
  county?: string;
  state?: string;
  postcode?: string;
}

interface NominatimItem {
  lat: string;
  lon: string;
  display_name: string;
  address?: NominatimAddress;
}

const CACHE_PRECISION = 5;
const MIN_INTERVAL_MS = 1100;
const cache = new Map<string, GeocodingResult>();
let lastRequestTime = 0;

function cacheKey(lat: number, lng: number): string {
  return `${lat.toFixed(CACHE_PRECISION)},${lng.toFixed(CACHE_PRECISION)}`;
}

async function rateLimitedFetch(url: string): Promise<Response> {
  const elapsed = Date.now() - lastRequestTime;
  if (elapsed < MIN_INTERVAL_MS) {
    await new Promise((resolve) => setTimeout(resolve, MIN_INTERVAL_MS - elapsed));
  }
  lastRequestTime = Date.now();
  return fetch(url, {
    headers: {
      "User-Agent": "112Bilgoraj/1.0 (kontakt@112bilgoraj.pl)",
      Accept: "application/json",
    },
  });
}

function toResult(item: NominatimItem): GeocodingResult {
  const address = item.address ?? {};
  return {
    lat: Number.parseFloat(item.lat),
    lng: Number.parseFloat(item.lon),
    displayName: item.display_name,
    road: address.road ?? null,
    houseNumber: address.house_number ?? null,
    village: address.village ?? null,
    town: address.town ?? null,
    city: address.city ?? null,
    county: address.county ?? null,
    state: address.state ?? null,
    postcode: address.postcode ?? null,
  };
}

export async function reverseGeocode(lat: number, lng: number): Promise<GeocodingResult | null> {
  const key = cacheKey(lat, lng);
  const cached = cache.get(key);
  if (cached) return cached;

  try {
    const url =
      "https://nominatim.openstreetmap.org/reverse?format=jsonv2" +
      `&lat=${lat}&lon=${lng}&zoom=18&addressdetails=1&accept-language=pl`;
    const response = await rateLimitedFetch(url);
    if (!response.ok) return null;
    const result = toResult((await response.json()) as NominatimItem);
    cache.set(key, result);
    return result;
  } catch {
    return null;
  }
}

export async function forwardGeocode(
  query: string,
  options: { limitToBilgoraj?: boolean } = {},
): Promise<GeocodingResult[]> {
  try {
    const viewbox = options.limitToBilgoraj ? "&viewbox=22.40,50.32,23.10,50.75&bounded=1" : "";
    const url =
      "https://nominatim.openstreetmap.org/search?format=jsonv2" +
      `&q=${encodeURIComponent(query)}&addressdetails=1&accept-language=pl&limit=5${viewbox}`;
    const response = await rateLimitedFetch(url);
    if (!response.ok) return [];
    const data = (await response.json()) as NominatimItem[];
    return data.map(toResult);
  } catch {
    return [];
  }
}

export function formatAddress(result: GeocodingResult): string {
  const parts: string[] = [];
  if (result.road) {
    parts.push(result.houseNumber ? `${result.road} ${result.houseNumber}` : result.road);
  }
  const place = result.city ?? result.town ?? result.village;
  if (place) parts.push(place);
  return parts.join(", ") || result.displayName.split(",").slice(0, 2).join(",");
}
