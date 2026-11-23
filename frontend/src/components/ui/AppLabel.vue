<script setup lang="ts">
import { cn } from "@/lib/utils";

withDefaults(defineProps<{ for?: string; class?: string }>(), { for: undefined, class: undefined });
</script>

<template>
  <label :for="$props.for" :class="cn('text-sm font-medium leading-none', $props.class)">
    <slot />
  </label>
</template>
