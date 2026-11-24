<script setup lang="ts">
import { computed } from "vue";
import LeafletMap, { type MapMarker } from "@/components/cms/LeafletMap.vue";
import { BILGORAJ_BOUNDS, BILGORAJ_CENTER } from "@/lib/geo";
import { formatAdPrice } from "@/lib/ads";
import type { MarketplaceAd } from "@/types";

const props = withDefaults(
  defineProps<{
    ads: MarketplaceAd[];
    userLat?: number;
    userLng?: number;
  }>(),
  { userLat: undefined, userLng: undefined },
);

const emit = defineEmits<{ select: [id: string] }>();

const mapped = computed(() =>
  props.ads.filter((ad) => typeof ad.lat === "number" && typeof ad.lng === "number"),
);

const center = computed<[number, number]>(() => {
  const first = mapped.value[0];
  if (first && typeof first.lat === "number" && typeof first.lng === "number") {
    return [first.lat, first.lng];
  }
  return BILGORAJ_CENTER;
});

const markers = computed<MapMarker[]>(() =>
  mapped.value.map((ad) => ({
    id: ad.id,
    lat: ad.lat as number,
    lng: ad.lng as number,
    title: ad.title,
    subtitle: `${formatAdPrice(ad.price)} · ${ad.city}`,
    color: ad.isPromoted ? "#f59e0b" : "#2563eb",
  })),
);
</script>

<template>
  <div class="overflow-hidden rounded-3xl border bg-card shadow-sm">
    <div class="h-[620px] w-full">
      <LeafletMap
        :center="center"
        :zoom="11"
        :markers="markers"
        :bounds="BILGORAJ_BOUNDS"
        :min-zoom="9"
        class="h-full w-full"
        @marker-click="emit('select', $event)"
      />
    </div>
  </div>
</template>
