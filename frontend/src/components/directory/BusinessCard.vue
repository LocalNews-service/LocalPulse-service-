<script setup lang="ts">
import { computed } from "vue";
import { Clock, MapPin, Navigation, Phone, Star } from "lucide-vue-next";
import type { DirectoryBusiness } from "@/api/directory.api";
import { navigationUrl, phoneHref, todayHours } from "@/lib/directory";

const props = defineProps<{ business: DirectoryBusiness }>();

const hours = computed(() => todayHours(props.business.openingHours));
const tel = computed(() => phoneHref(props.business.phone));
const route = computed(() =>
  navigationUrl(props.business.lat, props.business.lng, props.business.address),
);
const rating = computed(() => props.business.rating.average.toFixed(1));
</script>

<template>
  <article class="flex flex-col gap-4 rounded-3xl border bg-card p-5 shadow-sm transition-shadow hover:shadow-md">
    <div class="flex items-start justify-between gap-3">
      <div class="min-w-0">
        <RouterLink
          :to="`/firma/${business.slug}`"
          class="line-clamp-2 text-lg font-black leading-tight hover:text-primary"
        >
          {{ business.name }}
        </RouterLink>
        <p class="mt-1 flex items-center gap-1 text-sm text-muted-foreground">
          <MapPin class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
          <span class="truncate">{{ business.address }}</span>
        </p>
      </div>
      <span
        class="flex shrink-0 items-center gap-1 rounded-full bg-amber-500/15 px-2 py-1 text-sm font-bold text-amber-700 dark:text-amber-300"
        :aria-label="`Ocena ${rating} na 5`"
      >
        <Star class="h-3.5 w-3.5" aria-hidden="true" />
        {{ rating }}
        <span class="text-xs font-medium opacity-70">({{ business.rating.count }})</span>
      </span>
    </div>

    <p class="line-clamp-2 text-sm text-muted-foreground">{{ business.description }}</p>

    <div class="flex flex-wrap items-center gap-2 text-xs font-semibold">
      <span
        class="inline-flex items-center gap-1 rounded-full px-2 py-1"
        :class="hours.open ? 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300' : 'bg-muted text-muted-foreground'"
      >
        <Clock class="h-3.5 w-3.5" aria-hidden="true" />
        {{ hours.label }}
      </span>
      <span class="rounded-full bg-muted px-2 py-1 text-muted-foreground">{{ business.category }}</span>
      <span v-if="business.isPromoted" class="rounded-full bg-primary/10 px-2 py-1 text-primary">Promowane</span>
    </div>

    <div class="mt-auto flex flex-wrap gap-2">
      <a
        v-if="tel"
        :href="tel"
        class="inline-flex flex-1 items-center justify-center gap-1.5 rounded-2xl bg-primary px-3 py-2 text-sm font-bold text-primary-foreground hover:opacity-90"
        data-testid="business-call"
      >
        <Phone class="h-4 w-4" aria-hidden="true" />
        Zadzwoń
      </a>
      <a
        :href="route"
        target="_blank"
        rel="noreferrer"
        class="inline-flex flex-1 items-center justify-center gap-1.5 rounded-2xl border px-3 py-2 text-sm font-bold hover:bg-muted"
        data-testid="business-navigate"
      >
        <Navigation class="h-4 w-4" aria-hidden="true" />
        Nawiguj
      </a>
    </div>
  </article>
</template>
