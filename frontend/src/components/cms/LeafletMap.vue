<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from "vue";
import L from "leaflet";
import "leaflet/dist/leaflet.css";
import markerIcon2x from "leaflet/dist/images/marker-icon-2x.png";
import markerIcon from "leaflet/dist/images/marker-icon.png";
import markerShadow from "leaflet/dist/images/marker-shadow.png";

export interface MapMarker {
  id: string;
  lat: number;
  lng: number;
  title?: string;
  subtitle?: string;
  highlight?: boolean;
  color?: string;
  pulse?: boolean;
  count?: number;
}

const props = withDefaults(
  defineProps<{
    center: [number, number];
    zoom?: number;
    markers?: MapMarker[];
    bounds?: [[number, number], [number, number]];
    minZoom?: number;
    clickable?: boolean;
    circle?: { lat: number; lng: number; radius: number } | null;
    scrollWheelZoom?: boolean;
    class?: string;
  }>(),
  {
    zoom: 11,
    scrollWheelZoom: true,
    markers: () => [],
    bounds: undefined,
    minZoom: 10,
    clickable: false,
    class: "h-full w-full",
  },
);

const emit = defineEmits<{ select: [coords: { lat: number; lng: number }]; markerClick: [id: string] }>();

const container = ref<HTMLElement | null>(null);
let map: L.Map | null = null;
let layer: L.LayerGroup | null = null;
let circleLayer: L.Circle | null = null;

L.Icon.Default.mergeOptions({
  iconRetinaUrl: markerIcon2x,
  iconUrl: markerIcon,
  shadowUrl: markerShadow,
});

const iconCache = new Map<string, L.DivIcon>();

function severityIcon(color: string, pulse: boolean, count?: number): L.DivIcon {
  const key = `${color}-${pulse}-${count ?? ""}`;
  const cached = iconCache.get(key);
  if (cached) return cached;

  const size = count ? Math.min(56, 26 + Math.log2(count + 1) * 8) : 22;
  const label = count && count > 1 ? `<span style="font:800 12px/1 system-ui,sans-serif;margin-left:4px">${count}</span>` : "";
  const body = count
    ? `<div style="display:flex;align-items:center;justify-content:center;width:${size}px;height:${size}px;background:${color};color:#fff;border:3px solid white;border-radius:999px;box-shadow:0 8px 22px rgba(15,23,42,.35)"><span style="width:8px;height:8px;background:#fff;border-radius:999px"></span>${label}</div>`
    : `<div style="width:22px;height:22px;background:${color};border:3px solid white;border-radius:999px;box-shadow:0 8px 22px rgba(15,23,42,.35);${pulse ? `animation:lp-pulse 1.5s infinite;` : ""}"></div><style>@keyframes lp-pulse{0%,100%{box-shadow:0 0 0 0 ${color}88}50%{box-shadow:0 0 0 12px ${color}00}}</style>`;

  const icon = L.divIcon({
    className: "",
    html: body,
    iconSize: [size, size],
    iconAnchor: [size / 2, size / 2],
  });

  iconCache.set(key, icon);
  return icon;
}

function isInsideBounds(lat: number, lng: number): boolean {
  if (!props.bounds) return true;
  const [[south, west], [north, east]] = props.bounds;
  return lat >= south && lat <= north && lng >= west && lng <= east;
}

function renderMarkers(): void {
  if (!map || !layer) return;
  layer.clearLayers();

  for (const marker of props.markers) {
    const point = L.marker([marker.lat, marker.lng], {
      icon: marker.color || marker.count ? severityIcon(marker.color ?? "#2563eb", marker.pulse ?? false, marker.count) : undefined,
    });
    if (marker.title) {
      point.bindPopup(
        `<strong>${marker.title}</strong>${marker.subtitle ? `<br/><span>${marker.subtitle}</span>` : ""}`,
      );
    }
    if (marker.highlight) {
      point.setZIndexOffset(1000);
    }
    point.on("click", () => emit("markerClick", marker.id));
    point.addTo(layer);
  }
}

function renderCircle(): void {
  if (!map) return;
  circleLayer?.remove();
  circleLayer = null;
  if (!props.circle) return;
  circleLayer = L.circle([props.circle.lat, props.circle.lng], {
    radius: props.circle.radius,
    color: "#2563eb",
    weight: 2,
    fillColor: "#2563eb",
    fillOpacity: 0.12,
  }).addTo(map);
}

onMounted(() => {
  if (!container.value) return;

  map = L.map(container.value, {
    center: props.center,
    zoom: props.zoom,
    minZoom: props.minZoom,
    scrollWheelZoom: props.scrollWheelZoom,
  });

  L.tileLayer("https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png", {
    attribution: "© OpenStreetMap",
    maxZoom: 19,
  }).addTo(map);

  if (props.bounds) {
    const bounds = L.latLngBounds(props.bounds[0], props.bounds[1]);
    map.setMaxBounds(bounds.pad(0.1));
    map.fitBounds(bounds, { padding: [20, 20] });
  }

  layer = L.layerGroup().addTo(map);

  if (props.clickable) {
    map.on("click", (event: L.LeafletMouseEvent) => {
      if (!isInsideBounds(event.latlng.lat, event.latlng.lng)) return;
      emit("select", { lat: event.latlng.lat, lng: event.latlng.lng });
    });
  }

  renderMarkers();
  renderCircle();
  setTimeout(() => map?.invalidateSize(), 150);
});

watch(
  () => props.markers,
  () => renderMarkers(),
  { deep: true },
);

watch(
  () => props.circle,
  () => renderCircle(),
  { deep: true },
);

watch(
  () => props.center,
  (center) => map?.setView(center),
);

onBeforeUnmount(() => {
  map?.remove();
  map = null;
  layer = null;
});

defineExpose({
  flyTo: (lat: number, lng: number, zoom = 14) => map?.setView([lat, lng], zoom),
});
</script>

<template>
  <div ref="container" :class="props.class" data-testid="leaflet-map" />
</template>
