<script setup lang="ts">
import { computed } from "vue";
import LeafletMap, { type MapMarker } from "@/components/cms/LeafletMap.vue";
import { BILGORAJ_BOUNDS } from "@/lib/geo";

const props = defineProps<{ lat: number; lng: number; city: string; radiusMeters?: number }>();

const RADIUS_METERS = props.radiusMeters ?? 600;

const center = computed<[number, number]>(() => [props.lat, props.lng]);
const markers = computed<MapMarker[]>(() => [
  { id: "approx", lat: props.lat, lng: props.lng, title: props.city, subtitle: "Lokalizacja przybliżona" },
]);
const circle = computed(() => ({ lat: props.lat, lng: props.lng, radius: RADIUS_METERS }));
</script>

<template>
  <div class="relative h-56 overflow-hidden rounded-2xl border bg-muted">
    <LeafletMap
      :center="center"
      :zoom="13"
      :markers="markers"
      :circle="circle"
      :bounds="BILGORAJ_BOUNDS"
      :min-zoom="9"
      class="h-full w-full"
    />
    <div class="pointer-events-none absolute bottom-2 left-2 rounded-lg bg-background/90 px-2 py-1 text-[11px] font-semibold">
      Lokalizacja przybliżona ({{ city }})
    </div>
  </div>
</template>
