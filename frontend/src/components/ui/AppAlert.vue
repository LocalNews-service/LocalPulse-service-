<script setup lang="ts">
import { computed } from "vue";
import { cn } from "@/lib/utils";

const props = withDefaults(
  defineProps<{ variant?: "default" | "destructive" | "success" | "info"; class?: string }>(),
  { variant: "default", class: undefined },
);

const classes = computed(() =>
  cn(
    "relative w-full rounded-lg border p-4 text-sm [&>svg+div]:translate-y-[-3px]",
    props.variant === "destructive" && "border-destructive/50 text-destructive",
    props.variant === "success" && "border-emerald-300 bg-emerald-50 text-emerald-900",
    props.variant === "info" && "border-blue-300 bg-blue-50 text-blue-900",
    props.class,
  ),
);
</script>

<template>
  <div role="alert" :class="classes"><slot /></div>
</template>
