<script setup lang="ts">
import { cn } from "@/lib/utils";

withDefaults(defineProps<{ class?: string }>(), { class: undefined });
</script>

<template>
  <div :class="cn('flex flex-col space-y-1.5 p-6', $props.class)">
    <slot />
  </div>
</template>
