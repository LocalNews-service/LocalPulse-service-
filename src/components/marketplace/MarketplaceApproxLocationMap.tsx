import { useEffect } from "react";
import L from "leaflet";
import { Circle, MapContainer, Marker, TileLayer, useMap, useMapEvents } from "react-leaflet";
import "leaflet/dist/leaflet.css";
import markerIcon2x from "leaflet/dist/images/marker-icon-2x.png";
import markerIcon from "leaflet/dist/images/marker-icon.png";
import markerShadow from "leaflet/dist/images/marker-shadow.png";

L.Icon.Default.mergeOptions({ iconRetinaUrl: markerIcon2x, iconUrl: markerIcon, shadowUrl: markerShadow });

export interface ApproxCoords {
  lat: number;
  lng: number;
}

function anonymize(value: number) {
  return Number(value.toFixed(2));
}

function SyncView({ coords }: { coords: ApproxCoords }) {
  const map = useMap();
  useEffect(() => {
    map.setView([coords.lat, coords.lng], 12, { animate: true });
  }, [coords, map]);
  return null;
}

function ClickHandler({ onChange }: { onChange: (coords: ApproxCoords) => void }) {
  useMapEvents({
    click(event) {
      onChange({ lat: anonymize(event.latlng.lat), lng: anonymize(event.latlng.lng) });
    },
  });
  return null;
}

export default function MarketplaceApproxLocationMap({
  coords,
  onChange,
}: {
  coords: ApproxCoords;
  onChange: (coords: ApproxCoords) => void;
}) {
  return (
    <div className="overflow-hidden rounded-2xl border bg-muted">
      <div className="h-72 w-full">
        <MapContainer center={[coords.lat, coords.lng]} zoom={12} style={{ height: "100%", width: "100%" }} scrollWheelZoom>
          <TileLayer attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>' url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png" />
          <SyncView coords={coords} />
          <ClickHandler onChange={onChange} />
          <Circle center={[coords.lat, coords.lng]} radius={1400} pathOptions={{ color: "#2563eb", fillOpacity: 0.12 }} />
          <Marker position={[coords.lat, coords.lng]} />
        </MapContainer>
      </div>
      <div className="border-t bg-background p-3 text-xs text-muted-foreground">
        Pokazujemy tylko przybliżony obszar. Dokładna lokalizacja jest zaokrąglana i nie będzie ujawniana publicznie.
      </div>
    </div>
  );
}

export function anonymizeCoords(lat: number, lng: number): ApproxCoords {
  return { lat: anonymize(lat), lng: anonymize(lng) };
}
