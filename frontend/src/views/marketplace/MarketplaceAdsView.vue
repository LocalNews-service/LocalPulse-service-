<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useQuery } from "@tanstack/vue-query";
import { Grid3X3, ListFilter, Map, Plus, Search } from "lucide-vue-next";
import AppBadge from "@/components/ui/AppBadge.vue";
import AppButton from "@/components/ui/AppButton.vue";
import MarketplaceAdCard from "@/components/marketplace/MarketplaceAdCard.vue";
import BrandMark from "@/components/brand/BrandMark.vue";
import MarketplaceAdFilters, { type AdsFilterValue } from "@/components/marketplace/MarketplaceAdFilters.vue";
import MarketplaceAdMap from "@/components/marketplace/MarketplaceAdMap.vue";
import SavedSearchesPanel from "@/components/marketplace/SavedSearchesPanel.vue";
import { fetchMarketplaceAds, fetchMarketplaceCategories, fetchMarketplaceFacets } from "@/api/marketplace.api";
import type { MarketplaceFilter } from "@/api/marketplace.api";
import { useAdsFavorites } from "@/composables/useAdsFavorites";
import { useSeo } from "@/composables/useSeo";
import { AD_PAGE_SIZE } from "@/lib/ads";
import { BRAND, CITY_LANDING } from "@/lib/brand";
import { getLoginUrl } from "@/lib/auth-redirects";
import { saveListState } from "@/lib/list-state";
import { useAuthStore } from "@/stores/auth";

const route = useRoute();
const router = useRouter();
const auth = useAuthStore();
const favorites = useAdsFavorites();

useSeo({
  title: "Ogłoszenia z całej Polski",
  description:
    "Ogłoszenia z całej Polski: sprzedam, kupię, oddam i społeczność. Filtruj po mieście, kategorii i cenie, przeglądaj na mapie.",
  url: "/ads",
  type: "website",
  jsonLd: {
    "@type": "CollectionPage",
    name: "Ogłoszenia z całej Polski",
    description: "Ogłoszenia lokalne z całej Polski: sprzedam, kupię, oddam.",
    url: `${BRAND.domain}/ads`,
    inLanguage: "pl-PL",
  },
});

const TYPES = [
  { value: "", label: "Wszystkie" },
  { value: "SELL", label: "Sprzedam" },
  { value: "BUY", label: "Kupię" },
  { value: "COMMUNITY", label: "Społeczność" },
];

const view = ref<"grid" | "map">("grid");
const mobileFilters = ref(false);

const filters = computed<AdsFilterValue>(() => ({
  search: stringQuery("search"),
  category: stringQuery("category"),
  city: stringQuery("city"),
  minPrice: stringQuery("minPrice"),
  maxPrice: stringQuery("maxPrice"),
  condition: stringQuery("condition"),
  sortBy: stringQuery("sortBy") || "newest",
}));

const activeType = computed(() => stringQuery("type"));
const page = computed(() => Number(stringQuery("page")) || 1);

function stringQuery(key: string): string {
  const value = route.query[key];
  return typeof value === "string" ? value : "";
}

const apiFilter = computed<MarketplaceFilter>(() => ({
  type: activeType.value || undefined,
  search: filters.value.search || undefined,
  category: filters.value.category || undefined,
  city: filters.value.city || undefined,
  minPrice: filters.value.minPrice ? Number(filters.value.minPrice) : undefined,
  maxPrice: filters.value.maxPrice ? Number(filters.value.maxPrice) : undefined,
  condition: filters.value.condition || undefined,
  sortBy: filters.value.sortBy,
  page: page.value,
  limit: AD_PAGE_SIZE,
}));

const categoriesQuery = useQuery({
  queryKey: ["marketplace", "categories"],
  queryFn: fetchMarketplaceCategories,
  staleTime: 60_000,
});

const adsQuery = useQuery({
  queryKey: computed(() => ["marketplace", "ads", apiFilter.value]),
  queryFn: () => fetchMarketplaceAds(apiFilter.value),
  staleTime: 20_000,
});

const facetsQuery = useQuery({
  queryKey: computed(() => ["marketplace", "facets", apiFilter.value]),
  queryFn: () => fetchMarketplaceFacets(apiFilter.value),
  staleTime: 60_000,
});

const facets = computed(() => facetsQuery.data.value);

const cityChips = computed(() => facets.value?.cities.slice(0, 8) ?? []);
const categoryChips = computed(() => facets.value?.categories.slice(0, 8) ?? []);

const savedSearchQuery = computed(() => {
  const params = new URLSearchParams();
  for (const [key, value] of Object.entries(route.query)) {
    if (typeof value === "string" && value) params.set(key, value);
  }
  params.delete("page");
  return params.toString();
});

const savedSearchLabel = computed(() => {
  const parts = [filters.value.search, filters.value.city, filters.value.category].filter(Boolean);
  return parts.join(" · ") || "Wszystkie oferty";
});

const ads = computed(() => adsQuery.data.value?.data ?? []);
const pagination = computed(() => adsQuery.data.value?.pagination);
const totalPages = computed(() => pagination.value?.totalPages ?? 1);

const newAdHref = computed(() =>
  auth.isAuthenticated ? "/ads/new" : getLoginUrl({ mode: "login", redirect: "/ads/new" }),
);

function updateQuery(patch: Record<string, string | undefined>): void {
  const next = { ...route.query };
  for (const [key, value] of Object.entries(patch)) {
    if (!value) delete next[key];
    else next[key] = value;
  }
  delete next.page;
  void router.push({ path: "/ads", query: next });
}

function setFilters(value: AdsFilterValue): void {
  updateQuery({
    search: value.search || undefined,
    category: value.category || undefined,
    city: value.city || undefined,
    minPrice: value.minPrice || undefined,
    maxPrice: value.maxPrice || undefined,
    condition: value.condition || undefined,
    sortBy: value.sortBy === "newest" ? undefined : value.sortBy,
  });
}

function resetFilters(): void {
  void router.push({ path: "/ads" });
}

function goToPage(next: number): void {
  void router.push({ path: "/ads", query: { ...route.query, page: String(next) } });
}

function openAd(id: string): void {
  void router.push(`/ads/${id}`);
}

function onListScroll(): void {
  saveListState(route.fullPath, window.scrollY);
}

onMounted(() => window.addEventListener("scroll", onListScroll, { passive: true }));
onBeforeUnmount(() => window.removeEventListener("scroll", onListScroll));


</script>

<template>
  <div class="container py-8">
    <section class="brand-banner mb-8 overflow-hidden rounded-[2rem] border border-white/10 p-6 shadow-xl md:p-10">
      <div class="grid gap-6 lg:grid-cols-[auto_1fr_auto] lg:items-center">
        <BrandMark size="lg" tone="light" class="hidden md:block" />
        <div>
          <AppBadge class="mb-3 bg-white/15 text-white hover:bg-white/20">Ogłoszenia w całej Polsce</AppBadge>
          <h1 class="brand-banner-title text-3xl font-black tracking-tight md:text-5xl">Ogłoszenia z całej Polski</h1>
          <p class="brand-banner-text mt-3 max-w-2xl text-sm md:text-base">
            Sprzedam, kupię i ogłoszenia grzecznościowe z każdego miasta: zdjęcia, lokalizacja,
            obserwowane oferty, rezerwacje, wiadomości i opinie o sprzedających.
          </p>
        </div>
        <AppButton :to="newAdHref" size="lg" class="rounded-2xl bg-white text-slate-950 hover:bg-white/90">
          <Plus class="h-5 w-5" /> Dodaj ogłoszenie
        </AppButton>
      </div>
    </section>

    <div class="mb-6 flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
      <div class="flex overflow-x-auto rounded-2xl border bg-card p-1 shadow-sm">
        <AppButton
          v-for="option in TYPES"
          :key="option.label"
          size="sm"
          class="rounded-xl"
          :variant="activeType === option.value ? 'default' : 'ghost'"
          @click="updateQuery({ type: option.value || undefined })"
        >
          {{ option.label }}
        </AppButton>
      </div>
      <div class="flex gap-2">
        <AppButton
          size="sm"
          :variant="view === 'grid' ? 'default' : 'outline'"
          @click="view = 'grid'"
        >
          <Grid3X3 class="h-4 w-4" /> Lista
        </AppButton>
        <AppButton size="sm" :variant="view === 'map' ? 'default' : 'outline'" @click="view = 'map'">
          <Map class="h-4 w-4" /> Mapa ofert
        </AppButton>
        <AppButton size="sm" variant="outline" class="md:hidden" @click="mobileFilters = !mobileFilters">
          <ListFilter class="h-4 w-4" /> Filtry
        </AppButton>
      </div>
    </div>

    <div class="grid gap-6 lg:grid-cols-[280px_1fr]">
      <aside>
        <MarketplaceAdFilters
          :model-value="filters"
          :categories="categoriesQuery.data.value ?? []"
          :open="mobileFilters"
          @update:model-value="setFilters"
          @reset="resetFilters"
        />
        <SavedSearchesPanel class="mt-4" :query="savedSearchQuery" :filters-label="savedSearchLabel" />
      </aside>

      <section class="min-w-0">
        <div v-if="cityChips.length || categoryChips.length" class="mb-4 flex flex-wrap gap-2">
          <button
            v-for="chip in cityChips"
            :key="`city-${chip.value}`"
            type="button"
            class="rounded-full border px-3 py-1.5 text-sm font-semibold transition-colors"
            :class="filters.city === chip.value ? 'border-primary bg-primary text-primary-foreground' : 'hover:bg-muted'"
            @click="updateQuery({ city: filters.city === chip.value ? undefined : chip.value })"
          >
            {{ chip.label }}
            <span class="ml-1 text-xs opacity-70">{{ chip.count }}</span>
          </button>
          <button
            v-for="chip in categoryChips"
            :key="`category-${chip.value}`"
            type="button"
            class="rounded-full border px-3 py-1.5 text-sm font-semibold transition-colors"
            :class="filters.category === chip.value ? 'border-primary bg-primary text-primary-foreground' : 'hover:bg-muted'"
            @click="updateQuery({ category: filters.category === chip.value ? undefined : chip.value })"
          >
            {{ chip.label }}
            <span class="ml-1 text-xs opacity-70">{{ chip.count }}</span>
          </button>
        </div>

        <div class="mb-4 flex items-center justify-between">
          <div>
            <h2 class="text-xl font-black">
              {{ adsQuery.isLoading.value ? "Ładowanie…" : `${pagination?.total ?? 0} ofert` }}
            </h2>
            <p class="text-sm text-muted-foreground">Promowane ogłoszenia są zawsze na górze wyników.</p>
          </div>
          <AppBadge v-if="auth.isAuthenticated" variant="outline">
            Obserwowane: {{ favorites.favoriteIds.value.size }}
          </AppBadge>
        </div>

        <MarketplaceAdMap v-if="view === 'map'" :ads="ads" @select="openAd" />

        <div v-else-if="adsQuery.isLoading.value" class="grid gap-5 sm:grid-cols-2 xl:grid-cols-3">
          <div v-for="index in 6" :key="index" class="h-96 animate-pulse rounded-3xl bg-muted" />
        </div>

        <div v-else-if="adsQuery.isError.value" class="rounded-3xl border border-dashed p-12 text-center">
          <AlertTriangle class="mx-auto mb-3 h-10 w-10 text-alert" />
          <h3 class="text-xl font-black">Nie udało się pobrać ogłoszeń</h3>
          <p class="mt-2 text-muted-foreground">Sprawdź połączenie z internetem i spróbuj ponownie.</p>
          <AppButton class="mt-4" variant="outline" @click="adsQuery.refetch()">Spróbuj ponownie</AppButton>
        </div>

        <div v-else-if="ads.length === 0" class="rounded-3xl border border-dashed p-12 text-center">
          <Search class="mx-auto mb-3 h-10 w-10 text-muted-foreground" />
          <h3 class="text-xl font-black">Nie znaleziono ogłoszeń</h3>
          <p class="mt-2 text-muted-foreground">Zmień filtry albo dodaj pierwszą ofertę w tej kategorii.</p>
          <div class="mt-4 flex flex-wrap justify-center gap-2">
            <AppButton variant="outline" @click="resetFilters">Wyczyść filtry</AppButton>
            <AppButton to="/ads/new">Dodaj ogłoszenie</AppButton>
          </div>
        </div>

        <div v-else class="grid gap-5 sm:grid-cols-2 xl:grid-cols-3">
          <MarketplaceAdCard
            v-for="ad in ads"
            :key="ad.id"
            :ad="ad"
            :is-favorite="favorites.isFavorite(ad.id)"
            :favorite-enabled="auth.isAuthenticated"
            @favorite="favorites.toggle"
          />
        </div>

        <div v-if="totalPages > 1" class="mt-8 flex items-center justify-center gap-2">
          <AppButton variant="outline" size="sm" :disabled="page <= 1" @click="goToPage(page - 1)">
            Poprzednia
          </AppButton>
          <span class="px-2 text-sm text-muted-foreground">Strona {{ page }} z {{ totalPages }}</span>
          <AppButton variant="outline" size="sm" :disabled="page >= totalPages" @click="goToPage(page + 1)">
            Następna
          </AppButton>
        </div>
      </section>
    </div>
  </div>

    <section class="mt-12 rounded-3xl border bg-card p-6 shadow-sm">
      <h2 class="mb-1 text-lg font-black tracking-tight">Ogłoszenia według miast</h2>
      <p class="mb-4 text-sm text-muted-foreground">
        Wybierz miasto i zobacz ogłoszenia, firmy oraz wydarzenia z Twojej okolicy.
      </p>
      <div class="flex flex-wrap gap-2">
        <RouterLink
          v-for="city in CITY_LANDING"
          :key="city"
          :to="{ path: '/ads', query: { city } }"
          class="rounded-full border px-3 py-1.5 text-sm font-medium text-foreground/80 transition-colors hover:border-primary/40 hover:bg-primary/5 hover:text-primary"
        >
          {{ city }}
        </RouterLink>
      </div>
      <p class="mt-4 text-xs text-muted-foreground">
        Serwis ogólnopolski — każdą miejscowość możesz też wpisać w filtry.
        <RouterLink :to="{ path: '/ads', query: { city: 'Warszawa' } }" class="font-semibold text-primary">
          Ogłoszenia Warszawa
        </RouterLink>
        ·
        <RouterLink :to="{ path: '/ads', query: { city: 'Kraków' } }" class="font-semibold text-primary">
          Ogłoszenia Kraków
        </RouterLink>
      </p>
    </section>
</template>
