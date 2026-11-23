<script setup lang="ts">
import { cn } from "@/lib/utils";

withDefaults(defineProps<{ class?: string }>(), { class: undefined });
</script>

<template>
  <div :class="cn('flex items-center p-6 pt-0', $props.class)">
    <slot />
  </div>
</template>
