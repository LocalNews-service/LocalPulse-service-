<script setup lang="ts">
import { computed } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { ArrowRight, LayoutGrid, MapPin, Newspaper, Store, Tag } from "lucide-vue-next";
import { fetchCategories, fetchLocalities } from "@/api/posts.api";
import { fetchMarketplaceCategories } from "@/api/marketplace.api";
import { fetchPortalBlocks } from "@/api/portal.api";
import type { PortalBlock } from "@/types";
import pl from "@/i18n/pl";

const { data: blocks } = useQuery({ queryKey: ["portal-blocks"], queryFn: fetchPortalBlocks, retry: false });
const { data: categories } = useQuery({ queryKey: ["categories"], queryFn: fetchCategories, retry: false });
const { data: localities } = useQuery({ queryKey: ["localities"], queryFn: fetchLocalities, retry: false });
const { data: adCategories } = useQuery({
  queryKey: ["marketplace", "categories"],
  queryFn: fetchMarketplaceCategories,
  retry: false,
  staleTime: 300_000,
});

const fallbackCategories = [
  { slug: "wiadomosci", label: "Wiadomości" },
  { slug: "biznes", label: "Biznes" },
  { slug: "sport", label: "Sport" },
  { slug: "kultura", label: "Kultura" },
  { slug: "technologie", label: "Technologie" },
  { slug: "zdrowie", label: "Zdrowie" },
];

const editorial = computed(() => {
  const list = categories.value ?? [];
  return list.length > 0 ? list.map((item) => ({ slug: item.slug, label: item.label })) : fallbackCategories;
});

const services = computed(() => [
  { label: pl.nav.map, to: "/mapa", icon: MapPin, hint: "Zdarzenia i ogłoszenia z całej Polski" },
  { label: "Ogłoszenia", to: "/ads", icon: Tag, hint: "Kupię, sprzedam, oddam" },
  { label: "Katalog firm", to: "/katalog-firm/firmy", icon: Store, hint: "Adresy, godziny, oceny" },
  { label: "Wydarzenia", to: "/wydarzenia", icon: Newspaper, hint: "Co się dzieje w okolicy" },
  { label: "Wszystkie kategorie", to: "/categories", icon: LayoutGrid, hint: "Pełna lista sekcji" },
  { label: "Dla Ciebie", to: "/dla-ciebie", icon: Newspaper, hint: "Materiały z Twoich kategorii" },
]);

const portalLinks = computed(() => (blocks.value ?? []).filter((block: PortalBlock) => block.type === "nav_link"));

const offers = computed(() =>
  (adCategories.value ?? []).slice(0, 12).map((item) => ({ slug: item.id, label: item.name })),
);

const places = computed(() => (localities.value ?? []).slice(0, 24));
</script>

<template>
  <nav aria-label="Menu portalu" class="space-y-6">
    <section class="rounded-xl border bg-card p-4">
      <h2 class="mb-3 flex items-center gap-2 text-sm font-black uppercase tracking-wide">
        <Newspaper class="h-4 w-4 text-primary" aria-hidden="true" />
        Działy redakcyjne
      </h2>
      <ul class="grid grid-cols-1 gap-1 sm:grid-cols-2">
        <li v-for="item in editorial" :key="item.slug">
          <RouterLink
            :to="`/kategoria/${item.slug}`"
            class="flex items-center justify-between gap-2 rounded-lg px-3 py-2 text-sm font-medium transition-colors hover:bg-muted"
          >
            {{ item.label }}
            <ArrowRight class="h-3.5 w-3.5 text-muted-foreground" aria-hidden="true" />
          </RouterLink>
        </li>
      </ul>
    </section>

    <section class="rounded-xl border bg-card p-4">
      <h2 class="mb-3 flex items-center gap-2 text-sm font-black uppercase tracking-wide">
        <LayoutGrid class="h-4 w-4 text-primary" aria-hidden="true" />
        Usługi i serwisy
      </h2>
      <ul class="grid grid-cols-1 gap-1 sm:grid-cols-2">
        <li v-for="item in services" :key="item.to">
          <RouterLink
            :to="item.to"
            class="group flex items-start gap-2 rounded-lg px-3 py-2 transition-colors hover:bg-muted"
          >
            <component :is="item.icon" class="mt-0.5 h-4 w-4 shrink-0 text-primary" aria-hidden="true" />
            <span class="min-w-0">
              <span class="block text-sm font-medium">{{ item.label }}</span>
              <span class="block text-xs text-muted-foreground">{{ item.hint }}</span>
            </span>
          </RouterLink>
        </li>
      </ul>
    </section>

    <section v-if="offers.length" class="rounded-xl border bg-card p-4">
      <h2 class="mb-3 flex items-center gap-2 text-sm font-black uppercase tracking-wide">
        <Tag class="h-4 w-4 text-primary" aria-hidden="true" />
        Kategorie ogłoszeń
      </h2>
      <ul class="flex flex-wrap gap-2">
        <li v-for="item in offers" :key="item.slug">
          <RouterLink
            :to="{ path: '/ads', query: { category: item.slug } }"
            class="inline-flex rounded-full border px-3 py-1 text-xs font-semibold transition-colors hover:border-primary/40 hover:bg-accent"
          >
            {{ item.label }}
          </RouterLink>
        </li>
      </ul>
    </section>

    <section v-if="places.length" class="rounded-xl border bg-card p-4">
      <h2 class="mb-3 flex items-center gap-2 text-sm font-black uppercase tracking-wide">
        <MapPin class="h-4 w-4 text-primary" aria-hidden="true" />
        Miejscowości
      </h2>
      <ul class="flex flex-wrap gap-2">
        <li v-for="item in places" :key="item.slug">
          <RouterLink
            :to="`/ogloszenia/${item.slug}`"
            class="inline-flex rounded-full border px-3 py-1 text-xs font-semibold transition-colors hover:border-primary/40 hover:bg-accent"
          >
            {{ item.label }}
          </RouterLink>
        </li>
      </ul>
    </section>

    <section v-if="portalLinks.length" class="rounded-xl border bg-card p-4">
      <h2 class="mb-3 text-sm font-black uppercase tracking-wide">Z redakcji</h2>
      <ul class="grid grid-cols-1 gap-1 sm:grid-cols-2">
        <li v-for="block in portalLinks" :key="block.id">
          <RouterLink
            v-if="block.href?.startsWith('/')"
            :to="block.href"
            class="block rounded-lg px-3 py-2 text-sm font-medium transition-colors hover:bg-muted"
          >
            {{ block.label }}
          </RouterLink>
          <a
            v-else
            :href="block.href ?? '#'"
            class="block rounded-lg px-3 py-2 text-sm font-medium transition-colors hover:bg-muted"
          >
            {{ block.label }}
          </a>
        </li>
      </ul>
    </section>
  </nav>
</template>
