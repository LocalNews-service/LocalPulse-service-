<script setup lang="ts">
import { Loader2 } from "lucide-vue-next";
import { cn } from "@/lib/utils";

withDefaults(defineProps<{ class?: string; label?: string }>(), {
  class: undefined,
  label: undefined,
});
</script>

<template>
  <span class="inline-flex items-center gap-2 text-muted-foreground" role="status">
    <Loader2 :class="cn('h-4 w-4 animate-spin', $props.class)" />
    <span v-if="$props.label" class="text-sm">{{ $props.label }}</span>
  </span>
</template>
