<script setup lang="ts">
import { computed } from "vue";
import { useQuery } from "@tanstack/vue-query";
import LeafletMap, { type MapMarker } from "@/components/cms/LeafletMap.vue";
import { fetchDirectoryMap } from "@/api/directory.api";
import { BILGORAJ_BOUNDS, BILGORAJ_CENTER } from "@/lib/geo";

const emit = defineEmits<{ select: [city: string] }>();

const map = useQuery({ queryKey: ["directory-map"], queryFn: fetchDirectoryMap, staleTime: 120_000 });

const cities = computed(() => map.data.value?.cities ?? []);

const markers = computed<MapMarker[]>(() =>
  cities.value.map((city) => ({
    id: city.city,
    lat: city.lat,
    lng: city.lng,
    title: city.city,
    subtitle: `${city.count} ${city.count === 1 ? "firma" : "firm"}`,
    color: "#2563eb",
    count: city.count,
  })),
);

const center = computed<[number, number]>(() => {
  const first = cities.value[0];
  return first ? [first.lat, first.lng] : BILGORAJ_CENTER;
});
</script>

<template>
  <div class="overflow-hidden rounded-3xl border bg-card shadow-sm">
    <div class="h-[460px] w-full">
      <LeafletMap
        :center="center"
        :zoom="10"
        :markers="markers"
        :bounds="BILGORAJ_BOUNDS"
        :min-zoom="8"
        class="h-full w-full"
        @marker-click="emit('select', $event)"
      />
    </div>
    <p class="border-t px-4 py-3 text-xs text-muted-foreground">
      Klastry pokazują liczbę firm w mieście. Wybierz miasto, aby zawęzić listę.
    </p>
  </div>
</template>
