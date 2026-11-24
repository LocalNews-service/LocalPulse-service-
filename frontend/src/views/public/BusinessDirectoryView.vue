<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import { useQuery } from "@tanstack/vue-query";
import { ArrowRight, MapPin, Phone, Sparkles, Store } from "lucide-vue-next";
import AppBadge from "@/components/ui/AppBadge.vue";
import AppButton from "@/components/ui/AppButton.vue";
import { fetchPublicBusinesses } from "@/api/business.api";
import { BUSINESS_CONTENT } from "@/data/footer-pages";
import { useSeo } from "@/composables/useSeo";

const route = useRoute();
const action = computed(() => (typeof route.params.action === "string" ? route.params.action : "index"));
const content = computed(() => BUSINESS_CONTENT[action.value] ?? BUSINESS_CONTENT.index);

const businessesQuery = useQuery({
  queryKey: ["business", "public"],
  queryFn: () => fetchPublicBusinesses(),
  staleTime: 60_000,
  retry: false,
});

const businesses = computed(() => businessesQuery.data.value ?? []);

useSeo({
  title: content.value.title,
  description: content.value.description,
  url: `/katalog-firm/${action.value === "index" ? "" : action.value}`,
});
</script>

<template>
  <div class="container py-8">
    <header class="mb-8 max-w-3xl">
      <h1 class="text-3xl font-black md:text-4xl">{{ content.title }}</h1>
      <p class="mt-2 text-muted-foreground">{{ content.description }}</p>
    </header>

    <div class="grid gap-6 lg:grid-cols-[1fr_280px]">
      <section class="space-y-4">
        <p v-if="businessesQuery.isLoading.value" class="text-sm text-muted-foreground">Ładowanie…</p>
        <div v-else-if="!businesses.length" class="rounded-3xl border border-dashed p-10 text-center">
          <Store class="mx-auto mb-3 h-9 w-9 text-muted-foreground" />
          <h2 class="text-lg font-black">Brak firm w katalogu</h2>
          <p class="mt-2 text-sm text-muted-foreground">Dodaj swoją firmę, aby pojawić się w katalogu.</p>
          <AppButton class="mt-4" variant="outline" to="/user/business/new">Dodaj firmę</AppButton>
        </div>
        <div v-else class="grid gap-4 sm:grid-cols-2">
          <article
            v-for="business in businesses"
            :key="business.id"
            class="space-y-2 rounded-2xl border bg-card p-5 shadow-sm"
          >
            <div class="flex items-center justify-between gap-2">
              <h2 class="font-black">{{ business.name }}</h2>
              <AppBadge v-if="business.isPromoted" class="gap-1">
                <Sparkles class="h-3 w-3" /> Promowana
              </AppBadge>
            </div>
            <p class="line-clamp-3 text-sm text-muted-foreground">{{ business.description }}</p>
            <div class="flex flex-wrap gap-3 text-xs text-muted-foreground">
              <span v-if="business.address" class="inline-flex items-center gap-1">
                <MapPin class="h-3.5 w-3.5" /> {{ business.address }}
              </span>
              <span v-if="business.phone" class="inline-flex items-center gap-1">
                <Phone class="h-3.5 w-3.5" /> {{ business.phone }}
              </span>
            </div>
          </article>
        </div>
      </section>

      <aside class="space-y-4">
        <div class="rounded-2xl border bg-card p-5 shadow-sm">
          <h2 class="font-black">Dodaj firmę</h2>
          <p class="mt-1 text-sm text-muted-foreground">
            Katalog firm jest bezpłatny. Wpis trafia do moderacji.
          </p>
          <AppButton class="mt-3" block to="/user/business/new">
            Dodaj wpis <ArrowRight class="h-4 w-4" />
          </AppButton>
        </div>
        <div v-for="(section, index) in content.sections" :key="index" class="rounded-2xl border bg-card p-5">
          <h3 v-if="section.heading" class="mb-2 font-bold">{{ section.heading }}</h3>
          <p v-for="(paragraph, pIndex) in section.paragraphs" :key="pIndex" class="mb-2 text-sm text-muted-foreground">
            {{ paragraph }}
          </p>
          <ul v-if="section.list" class="list-inside list-disc space-y-1 text-sm text-muted-foreground">
            <li v-for="(item, lIndex) in section.list" :key="lIndex">{{ item }}</li>
          </ul>
        </div>
      </aside>
    </div>
  </div>
</template>
