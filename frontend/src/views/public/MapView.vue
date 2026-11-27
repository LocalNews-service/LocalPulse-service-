<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { ExternalLink, Loader2, MapPin, Radio, RefreshCw } from "lucide-vue-next";
import AppBadge from "@/components/ui/AppBadge.vue";
import AppButton from "@/components/ui/AppButton.vue";
import LeafletMap, { type MapMarker } from "@/components/cms/LeafletMap.vue";
import CategoryFilter from "@/components/public/CategoryFilter.vue";
import { sampleIncidents, formatTimeAgo, getCategoryLabel, getSeverityColor, getSeverityLabel } from "@/data/sample-incidents";
import type { SampleIncident } from "@/data/sample-incidents";
import { fetchCategories, fetchLocalities, fetchMapPosts } from "@/api/posts.api";
import { fetchMarketplaceMapPoints } from "@/api/marketplace.api";
import { toIncident } from "@/lib/incident";
import { POLAND_BOUNDS, POLAND_CENTER, POLAND_ZOOM, isInPoland } from "@/lib/geo";
import { useSeo } from "@/composables/useSeo";
import { cn } from "@/lib/utils";
import pl from "@/i18n/pl";

const SEVERITY_COLORS: Record<string, string> = {
  critical: "#ef4444",
  high: "#f97316",
  medium: "#eab308",
  low: "#22c55e",
};

const category = ref("all");
const severity = ref("all");
const visibility = ref("all");
const locality = ref("all");
const selectedId = ref<string | null>(null);
const layer = ref<"all" | "events" | "ads">("all");

useSeo({
  title: "Mapa zdarzeń i ogłoszeń – cała Polska",
  description: "Interaktywna mapa zdarzeń i ogłoszeń z całej Polski: filtruj po kategorii, powadze i mieście.",
});

const { data: categories } = useQuery({ queryKey: ["categories"], queryFn: fetchCategories, retry: false });
const { data: localities } = useQuery({ queryKey: ["localities"], queryFn: fetchLocalities, retry: false });

const postsQuery = useQuery({
  queryKey: ["map-posts"],
  queryFn: fetchMapPosts,
  retry: false,
  staleTime: 60_000,
});

const adsQuery = useQuery({
  queryKey: ["map-ads"],
  queryFn: fetchMarketplaceMapPoints,
  retry: false,
  staleTime: 120_000,
});

const adPoints = computed(() =>
  (adsQuery.data.value ?? []).filter(
    (point) => typeof point.lat === "number" && typeof point.lng === "number" && isInPoland(point.lat, point.lng),
  ),
);

const sourceIncidents = computed<SampleIncident[]>(() => {
  const live = (postsQuery.data.value ?? [])
    .filter((post) => locality.value === "all" || post.localitySlugs?.includes(locality.value))
    .map(toIncident)
    .filter(
      (incident) =>
        Number.isFinite(incident.coordinates?.lat) &&
        Number.isFinite(incident.coordinates?.lng) &&
        isInPoland(incident.coordinates.lat, incident.coordinates.lng),
    );

  if (live.length > 0) return live;

  return sampleIncidents.filter((incident) => isInPoland(incident.coordinates.lat, incident.coordinates.lng));
});

const filtered = computed(() => {
  if (layer.value === "ads") return [];
  return sourceIncidents.value.filter((incident) => {
    const categoryMatch =
      category.value === "all" ||
      incident.category === category.value ||
      (incident as SampleIncident & { categorySlug?: string }).categorySlug === category.value;
    const severityMatch = severity.value === "all" || incident.severity === severity.value;
    const visibilityMatch =
      visibility.value === "all" ||
      (visibility.value === "live" && incident.isLive) ||
      (visibility.value === "breaking" && incident.isBreaking);
    return categoryMatch && severityMatch && visibilityMatch;
  });
});

const selected = computed(() => filtered.value.find((incident) => incident.id === selectedId.value) ?? null);
const isLiveData = computed(() => Boolean(postsQuery.data.value?.length));

const AD_COLOR = "#0ea5e9";

const markers = computed<MapMarker[]>(() => {
  const events = filtered.value.map((incident) => ({
    id: incident.id,
    lat: incident.coordinates.lat,
    lng: incident.coordinates.lng,
    title: incident.title,
    subtitle: incident.location,
    color: SEVERITY_COLORS[incident.severity] ?? "#eab308",
    pulse: incident.severity === "critical",
  }));

  if (layer.value === "events") return events;

  const offers = adPoints.value.map((point) => ({
    id: `ad-${point.id}`,
    lat: point.lat as number,
    lng: point.lng as number,
    title: point.title,
    subtitle: point.city,
    color: AD_COLOR,
  }));

  return [...events, ...offers];
});

const categoryOptions = computed(() =>
  categories.value && categories.value.length > 0
    ? categories.value.map((entry) => ({ id: entry.id, slug: entry.slug, label: entry.label }))
    : undefined,
);

watch(filtered, (list) => {
  if (selectedId.value && !list.some((incident) => incident.id === selectedId.value)) {
    selectedId.value = null;
  }
});
</script>

<template>
  <div class="flex h-[calc(100vh-3.5rem)] w-full flex-col overflow-hidden bg-background">
    <div class="border-b bg-card/80 px-4 py-3 backdrop-blur-sm">
      <div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
        <div class="flex min-w-0 items-center gap-3">
          <div class="rounded-full bg-primary/10 p-2 text-primary">
            <MapPin class="h-4 w-4" />
          </div>
          <div class="min-w-0">
            <h1 class="truncate text-sm font-black md:text-base">Mapa zdarzeń i ogłoszeń – cała Polska</h1>
            <div class="mt-0.5 flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
              <span>{{ markers.length }} punktów na mapie</span>
              <span>•</span>
              <span>{{ isLiveData ? "Dane z API" : "Tryb przykładowy, gdy API nie ma postów" }}</span>
              <Loader2 v-if="postsQuery.isFetching.value" class="h-3 w-3 animate-spin" />
            </div>
          </div>
          <AppBadge class="bg-alert text-alert-foreground">
            <Radio class="mr-1 h-3 w-3 animate-pulse-live" />
            LIVE
          </AppBadge>
        </div>

        <div class="flex flex-col gap-2 md:flex-row md:items-center">
          <CategoryFilter :selected="category" :categories="categoryOptions" @select="category = $event" />

          <select
            v-model="severity"
            class="h-9 w-full rounded-md border border-input bg-background px-3 text-sm md:w-40"
            aria-label="Powaga"
          >
            <option value="all">Każda powaga</option>
            <option value="critical">Krytyczne</option>
            <option value="high">Wysokie</option>
            <option value="medium">Średnie</option>
            <option value="low">Niskie</option>
          </select>

          <select
            v-model="visibility"
            class="h-9 w-full rounded-md border border-input bg-background px-3 text-sm md:w-40"
            aria-label="Typ"
          >
            <option value="all">Wszystkie</option>
            <option value="live">Tylko live</option>
            <option value="breaking">Tylko pilne</option>
          </select>

          <select
            v-model="layer"
            class="h-9 w-full rounded-md border border-input bg-background px-3 text-sm md:w-44"
            aria-label="Warstwa mapy"
          >
            <option value="all">Zdarzenia i ogłoszenia</option>
            <option value="events">Tylko zdarzenia</option>
            <option value="ads">Tylko ogłoszenia</option>
          </select>

          <select
            v-model="locality"
            class="h-9 w-full rounded-md border border-input bg-background px-3 text-sm md:w-44"
            aria-label="Rejon"
          >
            <option value="all">Cała Polska</option>
            <option v-for="item in localities ?? []" :key="item.slug" :value="item.slug">{{ item.label }}</option>
          </select>

          <AppButton
            variant="outline"
            size="sm"
            class="shrink-0 gap-2"
            :disabled="postsQuery.isFetching.value"
            @click="postsQuery.refetch()"
          >
            <RefreshCw :class="cn('h-3.5 w-3.5', postsQuery.isFetching.value && 'animate-spin')" />
            Odśwież
          </AppButton>
        </div>
      </div>
    </div>

    <div class="relative min-h-0 flex-1">
      <LeafletMap
        :center="POLAND_CENTER"
        :zoom="POLAND_ZOOM"
        :markers="markers"
        :bounds="POLAND_BOUNDS"
        :min-zoom="5"
        class="h-full w-full"
        @marker-click="selectedId = $event"
      />

      <aside
        class="pointer-events-none absolute inset-x-0 bottom-0 z-[1000] p-3 md:inset-x-auto md:right-0 md:top-0 md:flex md:w-[420px] md:flex-col md:justify-end md:p-4"
      >
        <div class="pointer-events-auto max-h-[46vh] overflow-y-auto rounded-2xl border bg-card/95 shadow-2xl backdrop-blur md:max-h-[calc(100vh-12rem)]">
          <div v-if="selected" class="p-5">
            <div class="flex items-start justify-between gap-3">
              <AppBadge :class="`${getSeverityColor(selected.severity)} text-xs`">
                {{ getSeverityLabel(selected.severity) }}
              </AppBadge>
              <AppButton variant="ghost" size="sm" @click="selectedId = null">{{ pl.map.close }}</AppButton>
            </div>
            <h2 class="mt-3 text-lg font-black leading-tight">{{ selected.title }}</h2>
            <p class="mt-2 text-sm text-muted-foreground">{{ selected.summary }}</p>

            <div class="mt-4 grid gap-2 text-sm">
              <div class="rounded-xl bg-muted/60 p-3">
                <p class="text-xs font-semibold uppercase tracking-wide text-muted-foreground">Lokalizacja</p>
                <p class="font-medium">{{ selected.location }}</p>
                <p class="mt-1 text-xs text-muted-foreground">
                  {{ selected.coordinates.lat.toFixed(5) }}, {{ selected.coordinates.lng.toFixed(5) }}
                </p>
              </div>
              <div class="flex flex-wrap gap-2 text-xs text-muted-foreground">
                <span>{{ getCategoryLabel(selected.category) }}</span>
                <span>•</span>
                <span>{{ formatTimeAgo(selected.timestamp) }}</span>
                <span v-if="selected.isLive" class="font-bold text-alert">• aktualizowane na żywo</span>
              </div>
            </div>

            <AppButton :to="`/artykuly/${selected.slug}`" class="mt-4 w-full gap-2">
              <ExternalLink class="h-4 w-4" />
              {{ pl.map.fullArticle }}
            </AppButton>
          </div>

          <div v-else class="p-4">
            <div class="mb-3 flex items-center justify-between">
              <div>
                <p class="text-sm font-black">Zdarzenia w regionie</p>
                <p class="text-xs text-muted-foreground">Kliknij punkt lub kartę, aby zobaczyć szczegóły.</p>
              </div>
              <Loader2 v-if="postsQuery.isLoading.value" class="h-4 w-4 animate-spin text-muted-foreground" />
            </div>

            <p
              v-if="filtered.length === 0"
              class="rounded-xl border border-dashed p-4 text-sm text-muted-foreground"
            >
              Brak zdarzeń dla wybranego filtra.
            </p>

            <div v-else class="space-y-2">
              <button
                v-for="incident in filtered"
                :key="incident.id"
                type="button"
                class="w-full rounded-xl border bg-background p-3 text-left transition hover:border-primary/40 hover:bg-accent/40"
                @click="selectedId = incident.id"
              >
                <div class="mb-1 flex items-center gap-2">
                  <AppBadge :class="`${getSeverityColor(incident.severity)} px-1.5 py-0 text-[10px]`">
                    {{ getSeverityLabel(incident.severity) }}
                  </AppBadge>
                  <Radio v-if="incident.isLive" class="h-3 w-3 text-alert" />
                  <span class="text-[10px] text-muted-foreground">{{ formatTimeAgo(incident.timestamp) }}</span>
                </div>
                <p class="line-clamp-1 text-sm font-semibold">{{ incident.title }}</p>
                <p class="line-clamp-1 text-xs text-muted-foreground">{{ incident.location }}</p>
              </button>
            </div>
          </div>
        </div>
      </aside>
    </div>
  </div>
</template>
