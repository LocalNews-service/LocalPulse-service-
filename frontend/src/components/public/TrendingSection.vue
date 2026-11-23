<script setup lang="ts">
import { computed } from "vue";
import { TrendingUp } from "lucide-vue-next";
import { formatTimeAgo, getCategoryLabel, sampleIncidents } from "@/data/sample-incidents";
import pl from "@/i18n/pl";

const trending = computed(() => [...sampleIncidents].sort((a, b) => b.views - a.views).slice(0, 5));
</script>

<template>
  <div class="rounded-xl border bg-card p-4">
    <div class="mb-4 flex items-center gap-2">
      <TrendingUp class="h-4 w-4 text-alert" />
      <h2 class="text-sm font-bold uppercase tracking-wide">{{ pl.trending.title }}</h2>
    </div>
    <div class="space-y-3">
      <RouterLink v-for="(item, index) in trending" :key="item.id" :to="`/artykuly/${item.slug}`" class="group flex gap-3">
        <span class="w-7 shrink-0 text-2xl font-black leading-none text-muted-foreground/40">{{ index + 1 }}</span>
        <div class="min-w-0">
          <p class="line-clamp-2 text-sm font-semibold leading-snug transition-colors group-hover:text-alert">
            {{ item.title }}
          </p>
          <span class="text-xs text-muted-foreground">
            {{ getCategoryLabel(item.category) }} · {{ formatTimeAgo(item.timestamp) }} ·
            {{ item.views.toLocaleString("pl-PL") }} {{ pl.trending.views }}
          </span>
        </div>
      </RouterLink>
    </div>
  </div>
</template>
