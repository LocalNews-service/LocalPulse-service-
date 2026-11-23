<script setup lang="ts">
import { cn } from "@/lib/utils";

withDefaults(defineProps<{ class?: string }>(), { class: undefined });
</script>

<template>
  <div :class="cn('rounded-lg border bg-card text-card-foreground shadow-sm', $props.class)">
    <slot />
  </div>
</template>
