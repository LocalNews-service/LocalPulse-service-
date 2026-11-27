export const BILGORAJ_CENTER: [number, number] = [50.5413, 22.7219];
export const BILGORAJ_ZOOM = 11;

export const BILGORAJ_BOUNDS: [[number, number], [number, number]] = [
  [50.32, 22.4],
  [50.75, 23.1],
];

export const CITY_COORDINATES: Record<string, [number, number]> = {
  biłgoraj: [50.5413, 22.7219],
  frampol: [50.6719, 22.6719],
  tarnogród: [50.3611, 22.7419],
  józefów: [50.4833, 23.05],
};

export function isInBilgorajCounty(lat: number, lng: number): boolean {
  const [[south, west], [north, east]] = BILGORAJ_BOUNDS;
  return lat >= south && lat <= north && lng >= west && lng <= east;
}

export function haversineDistance(
  from: { lat: number; lng: number },
  to: { lat: number; lng: number },
): number {
  const earthRadiusKm = 6371;
  const toRad = (value: number): number => (value * Math.PI) / 180;
  const dLat = toRad(to.lat - from.lat);
  const dLng = toRad(to.lng - from.lng);
  const a =
    Math.sin(dLat / 2) ** 2 +
    Math.cos(toRad(from.lat)) * Math.cos(toRad(to.lat)) * Math.sin(dLng / 2) ** 2;
  return earthRadiusKm * 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a));
}

// Poland's frame: the map starts here and never wanders past the borders.
export const POLAND_CENTER: [number, number] = [52.11, 19.4];
export const POLAND_ZOOM = 6;

export const POLAND_BOUNDS: [[number, number], [number, number]] = [
  [48.94, 14.07],
  [54.9, 24.16],
];

export function isInPoland(lat: number, lng: number): boolean {
  const [[south, west], [north, east]] = POLAND_BOUNDS;
  return lat >= south && lat <= north && lng >= west && lng <= east;
}
