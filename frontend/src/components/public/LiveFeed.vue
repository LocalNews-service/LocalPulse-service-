<script setup lang="ts">
import { Radio } from "lucide-vue-next";
import { liveFeedItems } from "@/data/live-feed";
import pl from "@/i18n/pl";
</script>

<template>
  <div class="rounded-xl border bg-card p-4">
    <div class="mb-4 flex items-center gap-2">
      <Radio class="h-4 w-4 animate-pulse-live text-alert" />
      <h2 class="text-sm font-bold uppercase tracking-wide">{{ pl.liveFeed.title }}</h2>
    </div>
    <div class="scrollbar-hide max-h-[400px] space-y-3 overflow-y-auto">
      <div
        v-for="item in liveFeedItems"
        :key="item.id"
        class="relative border-l-2 pl-4 transition-colors"
        :class="item.isNew ? 'border-alert' : 'border-border'"
      >
        <span
          v-if="item.isNew"
          class="absolute -left-1 top-1.5 h-2 w-2 animate-pulse-live rounded-full bg-alert"
        />
        <p class="text-sm leading-snug">{{ item.text }}</p>
        <span class="text-xs text-muted-foreground">{{ item.time }}</span>
      </div>
    </div>
  </div>
</template>
