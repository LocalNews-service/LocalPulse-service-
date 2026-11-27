<script setup lang="ts">
import { ChevronRight } from "lucide-vue-next";

defineProps<{ items: { name: string; path: string }[] }>();
</script>

<template>
  <nav aria-label="Ścieżka nawigacji" class="mb-4">
    <ol class="flex flex-wrap items-center gap-1 text-xs text-muted-foreground">
      <li v-for="(item, index) in items" :key="item.path" class="flex items-center gap-1">
        <RouterLink
          v-if="index < items.length - 1"
          :to="item.path"
          class="rounded transition-colors hover:text-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          {{ item.name }}
        </RouterLink>
        <span v-else aria-current="page" class="font-semibold text-foreground">{{ item.name }}</span>
        <ChevronRight v-if="index < items.length - 1" class="h-3 w-3" aria-hidden="true" />
      </li>
    </ol>
  </nav>
</template>
