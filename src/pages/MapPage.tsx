import { useEffect, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { ExternalLink, Loader2, MapPin, Radio, RefreshCw } from "lucide-react";
import L from "leaflet";
import {
  MapContainer,
  Marker,
  Popup,
  Rectangle,
  TileLayer,
  useMap,
} from "react-leaflet";
import "leaflet/dist/leaflet.css";
import markerIcon2x from "leaflet/dist/images/marker-icon-2x.png";
import markerIcon from "leaflet/dist/images/marker-icon.png";
import markerShadow from "leaflet/dist/images/marker-shadow.png";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import Header from "@/components/Header";
import SEOHead from "@/components/SEOHead";
import CategoryFilter from "@/components/CategoryFilter";
import {
  incidents as mockIncidents,
  formatTimeAgo,
  getCategoryLabel,
  getSeverityColor,
  getSeverityLabel,
  type Incident,
} from "@/data/mockData";
import { fetchCategories, fetchLocalities, fetchPublicPosts } from "@/Api/service/editor.service";
import pl from "@/i18n/pl";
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
const severityIconCache = new Map<string, L.DivIcon>();

function isInBilgorajCounty(lat: number, lng: number): boolean {
  return lat >= 50.32 && lat <= 50.75 && lng >= 22.4 && lng <= 23.1;
}

function createSeverityIcon(severity: string, active = false) {
  const cacheKey = `${severity}-${active}`;
  const cached = severityIconCache.get(cacheKey);
  if (cached) return cached;

  const color =
    severity === "critical"
      ? "#ef4444"
      : severity === "high"
        ? "#f97316"
        : severity === "low"
          ? "#22c55e"
          : "#eab308";

  const size = active ? 30 : 22;
  const icon = L.divIcon({
    className: "",
    html: `
      <div style="width:${size}px;height:${size}px;background:${color};border:3px solid white;border-radius:999px;box-shadow:0 8px 22px rgba(15,23,42,.35);${severity === "critical" ? `animation:lp-pulse 1.5s infinite;` : ""}"></div>
      <style>@keyframes lp-pulse{0%,100%{box-shadow:0 0 0 0 ${color}88}50%{box-shadow:0 0 0 12px ${color}00}}</style>
    `,
    iconSize: [size, size],
    iconAnchor: [size / 2, size / 2],
  });

  severityIconCache.set(cacheKey, icon);
  return icon;
}

function MapSetup({ incidents }: { incidents: Incident[] }) {
  const map = useMap();

  useEffect(() => {
    const bounds = L.latLngBounds(BILGORAJ_BOUNDS[0], BILGORAJ_BOUNDS[1]);
    map.setMaxBounds(bounds.pad(0.12));
    map.setMinZoom(10);
    map.invalidateSize();

    const markerPositions = incidents.map((incident) => [
      incident.coordinates.lat,
      incident.coordinates.lng,
    ]) as [number, number][];

    if (markerPositions.length > 1) {
      map.fitBounds(L.latLngBounds(markerPositions), {
        paddingTopLeft: [24, 24],
        paddingBottomRight: [420, 48],
        maxZoom: 13,
      });
    } else {
      map.fitBounds(bounds, { padding: [20, 20] });
    }
  }, [incidents, map]);

  return null;
}

function FlyToIncident({ incident }: { incident: Incident | null }) {
  const map = useMap();
  useEffect(() => {
    if (!incident) return;
    map.flyTo([incident.coordinates.lat, incident.coordinates.lng], 14, { duration: 0.8 });
  }, [incident, map]);
  return null;
}

function normalizeIncident(post: Incident): Incident {
  return {
    ...post,
    timestamp: post.timestamp instanceof Date ? post.timestamp : new Date(post.timestamp),
    coordinates: {
      lat: Number(post.coordinates?.lat ?? BILGORAJ_CENTER[0]),
      lng: Number(post.coordinates?.lng ?? BILGORAJ_CENTER[1]),
    },
  };
}

export default function MapPage() {
  const [category, setCategory] = useState("all");
  const [severity, setSeverity] = useState("all");
  const [visibility, setVisibility] = useState("all");
  const [locality, setLocality] = useState("all");
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [hoveredId, setHoveredId] = useState<string | null>(null);

  const { data: categories = [] } = useQuery({
    queryKey: ["categories"],
    queryFn: fetchCategories,
    retry: false,
  });

  const { data: localities = [] } = useQuery({
    queryKey: ["localities"],
    queryFn: fetchLocalities,
    retry: false,
  });

  const postsQuery = useQuery({
    queryKey: ["map-posts", locality],
    queryFn: () => fetchPublicPosts(locality !== "all" ? { locality } : undefined),
    retry: false,
    staleTime: 30_000,
  });

  const sourceIncidents = useMemo(() => {
    const live = (postsQuery.data ?? [])
      .map((post) => normalizeIncident(post as Incident))
      .filter((incident) =>
        isInBilgorajCounty(incident.coordinates.lat, incident.coordinates.lng)
      );

    if (live.length > 0) return live;

    return mockIncidents.filter((incident) =>
      isInBilgorajCounty(incident.coordinates.lat, incident.coordinates.lng)
    );
  }, [postsQuery.data]);

  const filtered = useMemo(
    () =>
      sourceIncidents.filter((incident) => {
        const categoryMatch =
          category === "all" ||
          incident.category === category ||
          (incident as Incident & { categorySlug?: string }).categorySlug === category;
        const severityMatch = severity === "all" || incident.severity === severity;
        const visibilityMatch =
          visibility === "all" ||
          (visibility === "live" && incident.isLive) ||
          (visibility === "breaking" && incident.isBreaking);
        return categoryMatch && severityMatch && visibilityMatch;
      }),
    [category, severity, sourceIncidents, visibility]
  );

  const selected = filtered.find((incident) => incident.id === selectedId) ?? null;
  const isLiveData = Boolean(postsQuery.data?.length);

  useEffect(() => {
    if (selectedId && !filtered.some((incident) => incident.id === selectedId)) {
      setSelectedId(null);
    }
  }, [filtered, selectedId]);

  return (
    <div className="flex h-screen w-screen flex-col overflow-hidden bg-background">
      <SEOHead
        title="Mapa – Powiat Biłgorajski"
        description="Interaktywna mapa zdarzeń z Biłgoraja i powiatu biłgorajskiego."
      />
      <Header />

      <div className="border-b bg-card/80 px-4 py-3 backdrop-blur-sm">
        <div className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
          <div className="flex min-w-0 items-center gap-3">
            <div className="rounded-full bg-primary/10 p-2 text-primary">
              <MapPin className="h-4 w-4" />
            </div>
            <div className="min-w-0">
              <h1 className="truncate text-sm font-black md:text-base">
                Powiat Biłgorajski – mapa zdarzeń
              </h1>
              <div className="mt-0.5 flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                <span>{filtered.length} punktów na mapie</span>
                <span>•</span>
                <span>{isLiveData ? "Dane z API" : "Tryb przykładowy, gdy API nie ma postów"}</span>
                {postsQuery.isFetching && <Loader2 className="h-3 w-3 animate-spin" />}
              </div>
            </div>
            <Badge className="bg-alert text-alert-foreground">
              <Radio className="mr-1 h-3 w-3 animate-pulse-live" />
              LIVE
            </Badge>
          </div>

          <div className="flex flex-col gap-2 md:flex-row md:items-center">
            <CategoryFilter categories={categories} selected={category} onSelect={setCategory} />
            <Select value={severity} onValueChange={setSeverity}>
              <SelectTrigger className="h-9 w-full md:w-40"><SelectValue placeholder="Powaga" /></SelectTrigger>
              <SelectContent>
                <SelectItem value="all">Każda powaga</SelectItem>
                <SelectItem value="critical">Krytyczne</SelectItem>
                <SelectItem value="high">Wysokie</SelectItem>
                <SelectItem value="medium">Średnie</SelectItem>
                <SelectItem value="low">Niskie</SelectItem>
              </SelectContent>
            </Select>
            <Select value={visibility} onValueChange={setVisibility}>
              <SelectTrigger className="h-9 w-full md:w-40"><SelectValue placeholder="Typ" /></SelectTrigger>
              <SelectContent>
                <SelectItem value="all">Wszystkie</SelectItem>
                <SelectItem value="live">Tylko live</SelectItem>
                <SelectItem value="breaking">Tylko pilne</SelectItem>
              </SelectContent>
            </Select>
            <Select value={locality} onValueChange={setLocality}>
              <SelectTrigger className="h-9 w-full md:w-44"><SelectValue placeholder="Rejon" /></SelectTrigger>
              <SelectContent>
                <SelectItem value="all">Cały powiat</SelectItem>
                {localities.map((item) => <SelectItem key={item.slug} value={item.slug}>{item.label}</SelectItem>)}
              </SelectContent>
            </Select>
            <Button
              variant="outline"
              size="sm"
              className="shrink-0 gap-2"
              onClick={() => postsQuery.refetch()}
              disabled={postsQuery.isFetching}
            >
              <RefreshCw className={cn("h-3.5 w-3.5", postsQuery.isFetching && "animate-spin")} />
              Odśwież
            </Button>
          </div>
        </div>
      </div>

      <div className="relative min-h-0 flex-1">
        <MapContainer
          center={BILGORAJ_CENTER}
          zoom={11}
          style={{ height: "100%", width: "100%" }}
          scrollWheelZoom
          className="z-0"
        >
          <TileLayer
            attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>'
            url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png"
          />
          <MapSetup incidents={filtered} />
          <FlyToIncident incident={selected} />
          <Rectangle
            bounds={BILGORAJ_BOUNDS as L.LatLngBoundsExpression}
            pathOptions={{ color: "#2563eb", weight: 2, opacity: 0.45, fillOpacity: 0.04, dashArray: "8, 4" }}
          />

          {filtered.map((incident) => (
            <Marker
              key={incident.id}
              position={[incident.coordinates.lat, incident.coordinates.lng]}
              icon={createSeverityIcon(
                incident.severity,
                incident.id === selectedId || incident.id === hoveredId
              )}
              eventHandlers={{
                click: () => setSelectedId(incident.id),
                mouseover: () => setHoveredId(incident.id),
                mouseout: () => setHoveredId(null),
              }}
            >
              <Popup>
                <div className="w-64 space-y-2">
                  <Badge className={`${getSeverityColor(incident.severity)} text-[10px]`}>
                    {getSeverityLabel(incident.severity)}
                  </Badge>
                  <p className="font-bold leading-snug">{incident.title}</p>
                  <p className="text-xs text-muted-foreground">{incident.location}</p>
                  <Button asChild size="sm" className="h-8 w-full gap-1 text-xs">
                    <Link to={`/artykuly/${incident.slug}`}>
                      {pl.map.fullArticle}
                      <ExternalLink className="h-3 w-3" />
                    </Link>
                  </Button>
                </div>
              </Popup>
            </Marker>
          ))}
        </MapContainer>

        <aside className="pointer-events-none absolute inset-x-0 bottom-0 z-[1000] p-3 md:inset-x-auto md:right-0 md:top-0 md:flex md:w-[420px] md:flex-col md:justify-end md:p-4">
          <div className="pointer-events-auto max-h-[46vh] overflow-y-auto rounded-2xl border bg-card/95 shadow-2xl backdrop-blur md:max-h-[calc(100vh-12rem)]">
            {selected ? (
              <div className="p-5">
                <div className="flex items-start justify-between gap-3">
                  <Badge className={`${getSeverityColor(selected.severity)} text-xs`}>
                    {getSeverityLabel(selected.severity)}
                  </Badge>
                  <Button variant="ghost" size="sm" onClick={() => setSelectedId(null)}>
                    {pl.map.close}
                  </Button>
                </div>
                <h2 className="mt-3 text-lg font-black leading-tight">{selected.title}</h2>
                <p className="mt-2 text-sm text-muted-foreground">{selected.summary}</p>

                <div className="mt-4 grid gap-2 text-sm">
                  <div className="rounded-xl bg-muted/60 p-3">
                    <p className="text-xs font-semibold uppercase tracking-wide text-muted-foreground">Lokalizacja</p>
                    <p className="font-medium">{selected.location}</p>
                    <p className="mt-1 text-xs text-muted-foreground">
                      {selected.coordinates.lat.toFixed(5)}, {selected.coordinates.lng.toFixed(5)}
                    </p>
                  </div>
                  <div className="flex flex-wrap gap-2 text-xs text-muted-foreground">
                    <span>{getCategoryLabel(selected.category)}</span>
                    <span>•</span>
                    <span>{formatTimeAgo(selected.timestamp)}</span>
                    {selected.isLive && (
                      <span className="font-bold text-alert">• aktualizowane na żywo</span>
                    )}
                  </div>
                </div>

                <Button asChild className="mt-4 w-full gap-2">
                  <Link to={`/artykuly/${selected.slug}`}>
                    <ExternalLink className="h-4 w-4" />
                    {pl.map.fullArticle}
                  </Link>
                </Button>
              </div>
            ) : (
              <div className="p-4">
                <div className="mb-3 flex items-center justify-between">
                  <div>
                    <p className="text-sm font-black">Zdarzenia w regionie</p>
                    <p className="text-xs text-muted-foreground">
                      Kliknij punkt lub kartę, aby zobaczyć szczegóły.
                    </p>
                  </div>
                  {postsQuery.isLoading && <Loader2 className="h-4 w-4 animate-spin text-muted-foreground" />}
                </div>

                {filtered.length === 0 ? (
                  <p className="rounded-xl border border-dashed p-4 text-sm text-muted-foreground">
                    Brak zdarzeń dla wybranego filtra.
                  </p>
                ) : (
                  <div className="space-y-2">
                    {filtered.map((incident) => (
                      <button
                        key={incident.id}
                        onClick={() => setSelectedId(incident.id)}
                        onMouseEnter={() => setHoveredId(incident.id)}
                        onMouseLeave={() => setHoveredId(null)}
                        className="w-full rounded-xl border bg-background p-3 text-left transition hover:border-primary/40 hover:bg-accent/40"
                      >
                        <div className="mb-1 flex items-center gap-2">
                          <Badge className={`${getSeverityColor(incident.severity)} px-1.5 py-0 text-[10px]`}>
                            {getSeverityLabel(incident.severity)}
                          </Badge>
                          {incident.isLive && <Radio className="h-3 w-3 text-alert" />}
                          <span className="text-[10px] text-muted-foreground">
                            {formatTimeAgo(incident.timestamp)}
                          </span>
                        </div>
                        <p className="line-clamp-1 text-sm font-semibold">{incident.title}</p>
                        <p className="line-clamp-1 text-xs text-muted-foreground">{incident.location}</p>
                      </button>
                    ))}
                  </div>
                )}
              </div>
            )}
          </div>
        </aside>
      </div>
    </div>
  );
}
