<script setup lang="ts">
import { computed } from "vue";
import { CARD_SIZES, imageSources } from "@/lib/image";

const props = withDefaults(
  defineProps<{
    src: string;
    alt: string;
    width?: number;
    height?: number;
    sizes?: string;
    eager?: boolean;
    class?: string;
  }>(),
  { width: 640, height: 360, sizes: CARD_SIZES, eager: false, class: undefined },
);

const sources = computed(() => imageSources(props.src));
</script>

<template>
  <img
    :src="sources.src"
    :srcset="sources.srcSet || undefined"
    :sizes="sources.srcSet ? props.sizes : undefined"
    :alt="props.alt"
    :width="props.width"
    :height="props.height"
    :loading="props.eager ? 'eager' : 'lazy'"
    :fetchpriority="props.eager ? 'high' : 'auto'"
    decoding="async"
    :class="props.class"
  />
</template>
