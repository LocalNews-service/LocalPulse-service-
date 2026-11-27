<script setup lang="ts">
import { Eye, MapPin, MessageSquare, Radio } from "lucide-vue-next";
import AppBadge from "@/components/ui/AppBadge.vue";
import {
  formatTimeAgo,
  getCategoryLabel,
  getSeverityColor,
  getSeverityLabel,
  type SampleIncident,
} from "@/data/sample-incidents";
import pl from "@/i18n/pl";

const props = defineProps<{ incident: SampleIncident }>();
</script>

<template>
  <RouterLink :to="`/artykuly/${props.incident.slug || props.incident.id}`" class="group block">
    <article class="flex gap-4 rounded-xl border bg-card p-3 transition-colors hover:bg-accent/50">
      <div class="relative h-24 w-24 shrink-0 overflow-hidden rounded-lg md:h-28 md:w-28">
        <img
          v-if="props.incident.imageUrl"
          :src="props.incident.imageUrl"
          :alt="props.incident.title"
          class="absolute inset-0 h-full w-full object-cover transition-transform duration-300 group-hover:scale-110"
          loading="lazy"
        />
        <div v-if="props.incident.isLive" class="absolute left-1 top-1">
          <AppBadge class="flex items-center gap-0.5 bg-alert px-1.5 py-0 text-[10px] text-alert-foreground">
            <Radio class="h-2.5 w-2.5 animate-pulse-live" /> {{ pl.hero.live }}
          </AppBadge>
        </div>
      </div>
      <div class="min-w-0 flex-1">
        <div class="mb-1 flex flex-wrap items-center gap-2">
          <AppBadge
            variant="outline"
            :class="`px-1.5 py-0 text-[10px] ${getSeverityColor(props.incident.severity)}`"
          >
            {{ getSeverityLabel(props.incident.severity).toUpperCase() }}
          </AppBadge>
          <span class="text-xs text-muted-foreground">{{ getCategoryLabel(props.incident.category) }}</span>
        </div>
        <h3 class="mb-1 line-clamp-2 text-sm font-bold leading-snug transition-colors group-hover:text-alert">
          {{ props.incident.title }}
        </h3>
        <div class="flex items-center gap-3 text-xs text-muted-foreground">
          <span class="flex items-center gap-1"><MapPin class="h-3 w-3" /> {{ props.incident.location }}</span>
          <span>{{ formatTimeAgo(props.incident.timestamp) }}</span>
        </div>
        <div class="mt-1 flex items-center gap-3 text-xs text-muted-foreground">
          <span class="flex items-center gap-1">
            <Eye class="h-3 w-3" /> {{ props.incident.views.toLocaleString("pl-PL") }}
          </span>
          <span class="flex items-center gap-1"><MessageSquare class="h-3 w-3" /> {{ props.incident.comments }}</span>
        </div>
      </div>
    </article>
  </RouterLink>
</template>
