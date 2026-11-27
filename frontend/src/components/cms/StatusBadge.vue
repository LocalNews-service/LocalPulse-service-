<script setup lang="ts">
import { computed } from "vue";
import type { SubmissionStatus } from "@/types";

const props = defineProps<{ status: SubmissionStatus | string }>();

const LABELS: Record<string, string> = {
  "czeka na realizację": "Oczekuje",
  zatwierdzone: "Zatwierdzone",
  "wrzucone na serwis": "Opublikowane",
  odrzucone: "Odrzucone",
};

const VARIANTS: Record<string, string> = {
  "czeka na realizację": "bg-amber-100 text-amber-800",
  zatwierdzone: "bg-blue-100 text-blue-800",
  "wrzucone na serwis": "bg-emerald-100 text-emerald-800",
  odrzucone: "bg-destructive/12 text-destructive",
};

const label = computed(() => LABELS[props.status] ?? props.status);
const variant = computed(() => VARIANTS[props.status] ?? "bg-muted text-muted-foreground");
</script>

<template>
  <span :class="`inline-flex items-center rounded-md px-2 py-0.5 text-xs font-semibold ${variant}`">
    {{ label }}
  </span>
</template>
