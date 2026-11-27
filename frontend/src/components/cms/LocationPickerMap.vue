<script setup lang="ts">
import { computed, ref } from "vue";
import LeafletMap, { type MapMarker } from "@/components/cms/LeafletMap.vue";
import { formatAddress, reverseGeocode } from "@/lib/geocoding";
import { BILGORAJ_BOUNDS, BILGORAJ_CENTER } from "@/lib/geo";
import { cn } from "@/lib/utils";

const props = withDefaults(
  defineProps<{ modelValue: { lat: number; lng: number } | null; class?: string }>(),
  { class: undefined },
);

const emit = defineEmits<{
  "update:modelValue": [coords: { lat: number; lng: number } | null];
  address: [label: string];
}>();

const center = ref<[number, number]>(
  props.modelValue ? [props.modelValue.lat, props.modelValue.lng] : BILGORAJ_CENTER,
);
const zoom = computed(() => (props.modelValue ? 14 : 11));

const markers = computed<MapMarker[]>(() =>
  props.modelValue
    ? [{ id: "picker", lat: props.modelValue.lat, lng: props.modelValue.lng, title: "Wybrana lokalizacja" }]
    : [],
);

async function handleSelect(coords: { lat: number; lng: number }): Promise<void> {
  emit("update:modelValue", coords);
  center.value = [coords.lat, coords.lng];
  const geo = await reverseGeocode(coords.lat, coords.lng);
  if (geo) emit("address", formatAddress(geo));
}
</script>

<template>
  <div :class="cn('relative h-32 overflow-hidden rounded-[2rem] border-2 border-border shadow-inner md:h-44', props.class)">
    <LeafletMap
      :center="center"
      :zoom="zoom"
      :markers="markers"
      :bounds="BILGORAJ_BOUNDS"
      :min-zoom="9"
      clickable
      class="h-full w-full"
      @select="handleSelect"
    />
    <div
      v-if="!props.modelValue"
      class="pointer-events-none absolute inset-0 z-[400] flex flex-col items-center justify-center bg-foreground/25"
    >
      <p class="text-[10px] font-black uppercase tracking-widest text-primary-foreground drop-shadow">
        Kliknij mapę, aby ustawić pinezkę
      </p>
    </div>
  </div>
</template>
