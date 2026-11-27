<script setup lang="ts">
import { ChevronRight, Home } from "lucide-vue-next";

export interface BreadcrumbItem {
  label: string;
  to?: string;
}

defineProps<{ items: BreadcrumbItem[] }>();
</script>

<template>
  <nav aria-label="Ścieżka nawigacji" class="mb-4">
    <ol class="flex flex-wrap items-center gap-1 text-xs text-muted-foreground" data-testid="breadcrumbs">
      <li>
        <RouterLink to="/" class="inline-flex items-center gap-1 hover:text-primary">
          <Home class="h-3.5 w-3.5" aria-hidden="true" />
          Start
        </RouterLink>
      </li>
      <li v-for="item in items" :key="item.label" class="flex items-center gap-1">
        <ChevronRight class="h-3.5 w-3.5 shrink-0 opacity-60" aria-hidden="true" />
        <RouterLink v-if="item.to" :to="item.to" class="hover:text-primary">{{ item.label }}</RouterLink>
        <span v-else aria-current="page" class="font-semibold text-foreground">{{ item.label }}</span>
      </li>
    </ol>
  </nav>
</template>
