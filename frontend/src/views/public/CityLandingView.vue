<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import { useQuery } from "@tanstack/vue-query";
import { MapPin } from "lucide-vue-next";
import AppBadge from "@/components/ui/AppBadge.vue";
import AppButton from "@/components/ui/AppButton.vue";
import MarketplaceAdCard from "@/components/marketplace/MarketplaceAdCard.vue";
import BrandMark from "@/components/brand/BrandMark.vue";
import { fetchMarketplaceAds } from "@/api/marketplace.api";
import { breadcrumbJsonLd, useSeo } from "@/composables/useSeo";
import { BRAND, CITY_LANDING, cityFromSlug, citySlug } from "@/lib/brand";

const route = useRoute();
const slug = computed(() => String(route.params.city ?? ""));
const city = computed(() => cityFromSlug(slug.value) ?? CITY_LANDING[0]);
const title = computed(() => `Ogłoszenia ${city.value} — sprzedam, kupię, oddam`);

const adsQuery = useQuery({
  queryKey: computed(() => ["city-ads", city.value]),
  queryFn: () => fetchMarketplaceAds({ city: city.value, limit: 12, sortBy: "newest" }),
  retry: false,
});

const ads = computed(() => adsQuery.data.value?.data ?? []);
const others = computed(() => CITY_LANDING.filter((item) => item !== city.value).slice(0, 12));

useSeo({
  title,
  description: computed(
    () =>
      `Ogłoszenia ${city.value}: sprzedam, kupię, oddam i usługi. ${BRAND.name} — ogólnopolski serwis ogłoszeniowy z filtrem po mieście.`,
  ),
  url: computed(() => `/ogloszenia/${citySlug(city.value)}`),
  jsonLd: computed(() =>
    breadcrumbJsonLd([
      { name: "Strona główna", path: "/" },
      { name: "Ogłoszenia", path: "/ads" },
      { name: city.value, path: `/ogloszenia/${citySlug(city.value)}` },
    ]),
  ),
});
</script>

<template>
  <div class="container py-10">
    <nav class="mb-4 text-sm text-muted-foreground" aria-label="Ścieżka nawigacji">
      <RouterLink to="/" class="hover:text-primary">Strona główna</RouterLink>
      <span class="mx-2">/</span>
      <RouterLink to="/ads" class="hover:text-primary">Ogłoszenia</RouterLink>
      <span class="mx-2">/</span>
      <span class="font-semibold text-foreground">{{ city }}</span>
    </nav>

    <section class="brand-banner mb-8 overflow-hidden rounded-[2rem] border border-white/10 p-6 shadow-xl md:p-10">
      <div class="grid gap-6 lg:grid-cols-[auto_1fr] lg:items-center">
        <BrandMark size="lg" tone="light" class="hidden md:block" />
        <div>
          <AppBadge class="mb-3 bg-white/15 text-white hover:bg-white/20">Ogłoszenia ogólnopolskie</AppBadge>
          <h1 class="brand-banner-title text-3xl font-black tracking-tight md:text-4xl">Ogłoszenia {{ city }}</h1>
          <p class="brand-banner-text mt-3 max-w-2xl text-sm md:text-base">
            Sprzedam, kupię i oddam w mieście {{ city }}. Przeglądaj oferty, filtruj po kategorii i cenie,
            pisz do sprzedających bezpośrednio w serwisie.
          </p>
        </div>
      </div>
    </section>

    <div class="flex flex-wrap gap-3">
      <AppButton :to="`/ads?city=${encodeURIComponent(city)}`">
        <MapPin class="h-4 w-4" /> Wszystkie ogłoszenia {{ city }}
      </AppButton>
      <AppButton to="/ads/new" variant="outline">Dodaj ogłoszenie</AppButton>
    </div>

    <section class="mt-10">
      <h2 class="mb-4 text-lg font-black tracking-tight">Najnowsze w mieście {{ city }}</h2>
      <div v-if="ads.length" class="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
        <MarketplaceAdCard v-for="item in ads" :key="item.id" :ad="item" />
      </div>
      <p v-else class="rounded-2xl border bg-card p-6 text-sm text-muted-foreground">
        Brak ogłoszeń w mieście {{ city }}. <RouterLink to="/ads/new" class="font-semibold text-primary">Dodaj pierwsze ogłoszenie</RouterLink>.
      </p>
    </section>

    <section class="mt-12 rounded-3xl border bg-card p-6 shadow-sm">
      <h2 class="mb-3 text-lg font-black tracking-tight">Ogłoszenia w innych miastach</h2>
      <div class="flex flex-wrap gap-2">
        <RouterLink
          v-for="item in others"
          :key="item"
          :to="`/ogloszenia/${citySlug(item)}`"
          class="rounded-full border px-3 py-1.5 text-sm font-medium text-foreground/80 transition-colors hover:border-primary/40 hover:bg-primary/5 hover:text-primary"
        >
          Ogłoszenia {{ item }}
        </RouterLink>
      </div>
    </section>
  </div>
</template>
