/**
 * Reverse geocoding dla powiatu biłgorajskiego
 * Używa darmowego Nominatim API (OpenStreetMap)
 *
 * Limity: max 1 req/s, wymagany User-Agent
 */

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
    raw: NominatimResponse;
}

interface NominatimAddress {
    house_number?: string;
    road?: string;
    neighbourhood?: string;
    village?: string;
    town?: string;
    city?: string;
    county?: string;
    state?: string;
    postcode?: string;
    country?: string;
}

interface NominatimResponse {
    place_id: number;
    licence: string;
    osm_type: string;
    osm_id: number;
    lat: string;
    lon: string;
    display_name: string;
    address: NominatimAddress;
    boundingbox: string[];
}

interface NominatimSearchResult {
    place_id: number;
    licence: string;
    osm_type: string;
    osm_id: number;
    lat: string;
    lon: string;
    display_name: string;
    address: NominatimAddress;
    boundingbox: string[];
}

// ——— Cache ———

const geocodeCache = new Map<string, GeocodingResult>();
const CACHE_KEY_PRECISION = 5; // ~1m dokładności

function cacheKey(lat: number, lng: number): string {
    return `${lat.toFixed(CACHE_KEY_PRECISION)},${lng.toFixed(CACHE_KEY_PRECISION)}`;
}

// ——— Rate limiter (1 req/s dla Nominatim) ———

let lastRequestTime = 0;
const MIN_INTERVAL_MS = 1100;

async function rateLimitedFetch(url: string): Promise<Response> {
    const now = Date.now();
    const elapsed = now - lastRequestTime;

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

// ——— Reverse geocoding (współrzędne → adres) ———

export async function reverseGeocode(
    lat: number,
    lng: number
): Promise<GeocodingResult | null> {
    const key = cacheKey(lat, lng);

    if (geocodeCache.has(key)) {
        return geocodeCache.get(key)!;
    }

    try {
        const url =
            `https://nominatim.openstreetmap.org/reverse?` +
            `format=jsonv2&lat=${lat}&lon=${lng}` +
            `&zoom=18&addressdetails=1&accept-language=pl`;

        const response = await rateLimitedFetch(url);

        if (!response.ok) {
            console.error(`Nominatim error: ${response.status}`);
            return null;
        }

        const data: NominatimResponse = await response.json();

        const result: GeocodingResult = {
            lat: parseFloat(data.lat),
            lng: parseFloat(data.lon),
            displayName: data.display_name,
            road: data.address.road ?? null,
            houseNumber: data.address.house_number ?? null,
            village: data.address.village ?? null,
            town: data.address.town ?? null,
            city: data.address.city ?? null,
            county: data.address.county ?? null,
            state: data.address.state ?? null,
            postcode: data.address.postcode ?? null,
            raw: data,
        };

        geocodeCache.set(key, result);
        return result;
    } catch (error) {
        console.error("Reverse geocoding failed:", error);
        return null;
    }
}

// ——— Forward geocoding (adres → współrzędne) ———

export async function forwardGeocode(
    query: string,
    options?: { limitToBilgoraj?: boolean }
): Promise<GeocodingResult[]> {
    try {
        const viewbox = options?.limitToBilgoraj
            ? `&viewbox=22.40,50.32,23.10,50.75&bounded=1`
            : "";

        const url =
            `https://nominatim.openstreetmap.org/search?` +
            `format=jsonv2&q=${encodeURIComponent(query)}` +
            `&addressdetails=1&accept-language=pl&limit=5${viewbox}`;

        const response = await rateLimitedFetch(url);

        if (!response.ok) return [];

        const data: NominatimSearchResult[] = await response.json();

        return data.map((item) => ({
            lat: parseFloat(item.lat),
            lng: parseFloat(item.lon),
            displayName: item.display_name,
            road: item.address.road ?? null,
            houseNumber: item.address.house_number ?? null,
            village: item.address.village ?? null,
            town: item.address.town ?? null,
            city: item.address.city ?? null,
            county: item.address.county ?? null,
            state: item.address.state ?? null,
            postcode: item.address.postcode ?? null,
            raw: item as unknown as NominatimResponse,
        }));
    } catch (error) {
        console.error("Forward geocoding failed:", error);
        return [];
    }
}

// ——— Snap to nearest road (przyciągnij punkt do drogi) ———

export async function snapToNearestRoad(
    lat: number,
    lng: number
): Promise<{ lat: number; lng: number; road: string | null } | null> {
    const result = await reverseGeocode(lat, lng);

    if (!result) return null;

    return {
        lat: result.lat,
        lng: result.lng,
        road: result.road,
    };
}

// ——— Batch geocoding z zachowaniem rate limit ———

export async function batchReverseGeocode(
    coordinates: { lat: number; lng: number }[]
): Promise<(GeocodingResult | null)[]> {
    const results: (GeocodingResult | null)[] = [];

    for (const coord of coordinates) {
        const result = await reverseGeocode(coord.lat, coord.lng);
        results.push(result);
    }

    return results;
}

// ——— Sformatuj adres do czytelnej postaci ———

export function formatAddress(result: GeocodingResult): string {
    const parts: string[] = [];

    if (result.road) {
        const roadWithNumber = result.houseNumber
            ? `${result.road} ${result.houseNumber}`
            : result.road;
        parts.push(roadWithNumber);
    }

    const place = result.city || result.town || result.village;
    if (place) {
        parts.push(place);
    }

    return parts.join(", ") || result.displayName.split(",").slice(0, 2).join(",");
}

// ——— Wyszukaj drogi w okolicy punktu (Overpass API) ———

export async function findNearbyRoads(
    lat: number,
    lng: number,
    radiusMeters = 200
): Promise<{ name: string; type: string; distance: number }[]> {
    try {
        const query = `
      [out:json][timeout:10];
      way(around:${radiusMeters},${lat},${lng})["highway"]["name"];
      out body;
    `;

        const response = await fetch("https://overpass-api.de/api/interpreter", {
            method: "POST",
            body: `data=${encodeURIComponent(query)}`,
            headers: { "Content-Type": "application/x-www-form-urlencoded" },
        });

        if (!response.ok) return [];

        const data = await response.json();

        const roads = data.elements.map(
            (el: { tags: { name: string; highway: string } }) => ({
                name: el.tags.name,
                type: el.tags.highway,
                distance: 0, // Overpass nie zwraca dystansu bezpośrednio
            })
        );

        // Deduplikacja po nazwie
        const unique = new Map<string, { name: string; type: string; distance: number }>();
        for (const road of roads) {
            if (!unique.has(road.name)) {
                unique.set(road.name, road);
            }
        }

        return Array.from(unique.values());
    } catch (error) {
        console.error("Overpass query failed:", error);
        return [];
    }
}