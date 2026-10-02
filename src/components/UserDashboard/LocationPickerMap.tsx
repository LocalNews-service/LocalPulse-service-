import { useEffect } from "react";
import L from "leaflet";
import {
    MapContainer,
    TileLayer,
    Marker,
    Rectangle,
    useMap,
    useMapEvents,
} from "react-leaflet";
import "leaflet/dist/leaflet.css";
import markerIcon2x from "leaflet/dist/images/marker-icon-2x.png";
import markerIcon from "leaflet/dist/images/marker-icon.png";
import markerShadow from "leaflet/dist/images/marker-shadow.png";
import { reverseGeocode, formatAddress } from "@/servicies/geocoding";
import { cn } from "@/lib/utils";

L.Icon.Default.mergeOptions({
    iconRetinaUrl: markerIcon2x,
    iconUrl: markerIcon,
    shadowUrl: markerShadow,
});

const BILGORAJ_BOUNDS = [
    [50.32, 22.4],
    [50.75, 23.1],
] as [[number, number], [number, number]];

const BILGORAJ_CENTER: [number, number] = [50.54, 22.72];
const BILGORAJ_ZOOM = 11;

function RestrictBounds() {
    const map = useMap();

    useEffect(() => {
        const bounds = L.latLngBounds(BILGORAJ_BOUNDS[0], BILGORAJ_BOUNDS[1]);
        map.setMaxBounds(bounds.pad(0.1));
        map.setMinZoom(10);
        map.fitBounds(bounds, { padding: [20, 20] });
    }, [map]);

    return null;
}

function MapClickHandler({
    onSelect,
}: {
    onSelect: (lat: number, lng: number) => void;
}) {
    useMapEvents({
        click(e) {
            if (!isInBilgorajCounty(e.latlng.lat, e.latlng.lng)) {
                return;
            }
            onSelect(e.latlng.lat, e.latlng.lng);
        },
    });
    return null;
}

function isInBilgorajCounty(lat: number, lng: number): boolean {
    return lat >= 50.32 && lat <= 50.75 && lng >= 22.4 && lng <= 23.1;
}

interface LocationPickerMapProps {
    value: { lat: number; lng: number } | null;
    onChange: (coords: { lat: number; lng: number }, addressLabel?: string) => void;
    className?: string;
}

export function LocationPickerMap({
    value,
    onChange,
    className,
}: LocationPickerMapProps) {
    const handleSelect = async (lat: number, lng: number) => {
        onChange({ lat, lng });
        const geo = await reverseGeocode(lat, lng);
        if (geo) {
            onChange({ lat, lng }, formatAddress(geo));
        }
    };

    return (
        <div
            className={cn(
                "relative h-32 md:h-44 rounded-[2rem] overflow-hidden border-2 border-slate-100 shadow-inner",
                className
            )}
        >
            <MapContainer
                center={value ? [value.lat, value.lng] : BILGORAJ_CENTER}
                zoom={value ? 14 : BILGORAJ_ZOOM}
                style={{ height: "100%", width: "100%" }}
                scrollWheelZoom={true}
                className="z-0"
            >
                <TileLayer
                    attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>'
                    url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png"
                />
                <RestrictBounds />
                <Rectangle
                    bounds={BILGORAJ_BOUNDS as L.LatLngBoundsExpression}
                    pathOptions={{
                        color: "#3b82f6",
                        weight: 2,
                        opacity: 0.4,
                        fillOpacity: 0.03,
                        dashArray: "8, 4",
                    }}
                />
                <MapClickHandler onSelect={handleSelect} />
                {value && (
                    <Marker position={[value.lat, value.lng]} />
                )}
            </MapContainer>
            {!value && (
                <div className="pointer-events-none absolute inset-0 z-[400] flex flex-col items-center justify-center bg-slate-900/25">
                    <p className="text-[10px] font-black text-white uppercase tracking-widest drop-shadow">
                        Kliknij mapę, aby ustawić pinezkę
                    </p>
                </div>
            )}
        </div>
    );
}
