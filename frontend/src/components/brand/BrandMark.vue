<script setup lang="ts">
import { computed } from "vue";

const props = withDefaults(defineProps<{ size?: "sm" | "md" | "lg"; tone?: "default" | "light" }>(), {
  size: "md",
  tone: "default",
});

const pixels = computed(() => (props.size === "sm" ? 32 : props.size === "lg" ? 56 : 40));

const srcset = computed(() =>
  [64, 128, 256]
    .map((width) => `/logo-${width}.webp ${width}w`)
    .join(", "),
);
</script>

<template>
  <picture>
    <source type="image/webp" :srcset="srcset" :sizes="`${pixels}px`" />
    <img
      :src="`/logo-${pixels <= 32 ? 64 : 128}.png`"
      :alt="tone === 'light' ? '' : 'Panorama Kraju'"
      :width="pixels"
      :height="Math.round(pixels * 0.667)"
      decoding="async"
      :class="[
        'shrink-0 rounded-lg object-contain',
        size === 'sm' ? 'h-8 w-8' : size === 'lg' ? 'h-14 w-14' : 'h-10 w-10',
        tone === 'light' ? 'bg-white/95 p-0.5' : '',
      ]"
    />
  </picture>
</template>
