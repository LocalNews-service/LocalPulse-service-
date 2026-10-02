import { Link } from "react-router-dom";
import L from "leaflet";
import { MapContainer, Marker, Popup, TileLayer, Circle, useMap } from "react-leaflet";
import { useEffect } from "react";
import "leaflet/dist/leaflet.css";
import markerIcon2x from "leaflet/dist/images/marker-icon-2x.png";
import markerIcon from "leaflet/dist/images/marker-icon.png";
import markerShadow from "leaflet/dist/images/marker-shadow.png";
import { Button } from "@/components/ui/button";
import type { MarketplaceAd } from "@/Api/service/marketplace.service";
import { formatMarketplacePrice, getMarketplaceTypeLabel } from "./MarketplaceAdCard";

L.Icon.Default.mergeOptions({ iconRetinaUrl: markerIcon2x, iconUrl: markerIcon, shadowUrl: markerShadow });

const CENTER: [number, number] = [50.541, 22.722];

function FitBounds({ ads }: { ads: MarketplaceAd[] }) {
  const map = useMap();
  useEffect(() => {
    const points = ads.filter((ad) => ad.lat && ad.lng).map((ad) => [ad.lat!, ad.lng!] as [number, number]);
    if (points.length > 1) map.fitBounds(L.latLngBounds(points), { padding: [36, 36], maxZoom: 13 });
    else if (points.length === 1) map.setView(points[0], 13);
  }, [ads, map]);
  return null;
}

export default function MarketplaceAdMap({
  ads,
  userLat,
  userLng,
  radiusKm,
}: {
  ads: MarketplaceAd[];
  userLat?: number;
  userLng?: number;
  radiusKm?: number;
}) {
  const mapped = ads.filter((ad) => typeof ad.lat === "number" && typeof ad.lng === "number");

  return (
    <div className="overflow-hidden rounded-3xl border bg-card shadow-sm">
      <div className="h-[620px] w-full">
        <MapContainer center={CENTER} zoom={11} style={{ height: "100%", width: "100%" }} scrollWheelZoom>
          <TileLayer attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>' url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png" />
          <FitBounds ads={mapped} />
          {userLat && userLng && radiusKm && <Circle center={[userLat, userLng]} radius={radiusKm * 1000} pathOptions={{ color: "#2563eb", fillOpacity: 0.06 }} />}
          {mapped.map((ad) => (
            <Marker key={ad.id} position={[ad.lat!, ad.lng!]}>
              <Popup>
                <div className="w-64 space-y-2">
                  <p className="text-[10px] font-bold uppercase text-primary">{getMarketplaceTypeLabel(ad.type)}</p>
                  <p className="font-black leading-snug">{ad.title}</p>
                  <p className="text-sm font-bold">{formatMarketplacePrice(ad.price)}</p>
                  <p className="text-xs text-muted-foreground">{ad.city} · {ad.category?.name}</p>
                  <Button asChild size="sm" className="w-full"><Link to={`/ads/${ad.id}`}>Szczegóły</Link></Button>
                </div>
              </Popup>
            </Marker>
          ))}
        </MapContainer>
      </div>
    </div>
  );
}
