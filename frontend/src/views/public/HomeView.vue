<script setup lang="ts">
import { computed, ref } from "vue";
import { onBeforeUnmount, onMounted } from "vue";
import { useRoute } from "vue-router";
import { useQuery } from "@tanstack/vue-query";
import { saveListState } from "@/lib/list-state";
import HeroSection from "@/components/public/HeroSection.vue";
import IncidentCard from "@/components/public/IncidentCard.vue";
import CategoryFilter from "@/components/public/CategoryFilter.vue";
import { sampleIncidents } from "@/data/sample-incidents";
import { fetchPosts, fetchCategories } from "@/api/posts.api";
import { toIncident } from "@/lib/incident";
import { useSeo } from "@/composables/useSeo";
import { Clock, TrendingUp } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import AppSkeleton from "@/components/ui/AppSkeleton.vue";
import StatePanel from "@/components/ui/StatePanel.vue";
import pl from "@/i18n/pl";

const selectedCategory = ref("all");

useSeo({ title: pl.nav.home, description: pl.index.metaDescription, type: "website" });

const route = useRoute();

function onListScroll(): void {
  saveListState(route.fullPath, window.scrollY);
}

onMounted(() => window.addEventListener("scroll", onListScroll, { passive: true }));
onBeforeUnmount(() => window.removeEventListener("scroll", onListScroll));

const { data: categories } = useQuery({
  queryKey: ["categories"],
  queryFn: fetchCategories,
  retry: false,
});

const { data: posts, isError, isLoading, refetch } = useQuery({
  queryKey: ["posts", selectedCategory],
  queryFn: () => fetchPosts({ category: selectedCategory.value }),
  retry: false,
});

const list = computed(() => {
  if (!isError.value && posts.value && posts.value.length > 0) {
    return posts.value.map(toIncident);
  }
  return sampleIncidents;
});

const filtered = computed(() =>
  selectedCategory.value === "all"
    ? list.value
    : list.value.filter(
        (incident) =>
          incident.category === selectedCategory.value ||
          (incident as { categorySlug?: string }).categorySlug === selectedCategory.value,
      ),
);

const mostRead = computed(() => [...list.value].sort((a, b) => b.views - a.views).slice(0, 5));

const latest = computed(() =>
  [...list.value].sort((a, b) => new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime()).slice(0, 5),
);

const categoryOptions = computed(() =>
  categories.value && categories.value.length > 0
    ? categories.value.map((entry) => ({ id: entry.id, slug: entry.slug, label: entry.label }))
    : undefined,
);
</script>

<template>
  <div>
    <HeroSection :incidents="filtered" />

    <div class="container pb-12">
      <div class="grid gap-8 lg:grid-cols-[1fr_320px]">
        <div class="space-y-4">
          <div class="flex items-center justify-between">
            <h2 class="text-lg font-bold">{{ pl.index.latestIncidents }}</h2>
            <RouterLink to="/szukaj" class="text-sm font-semibold text-primary hover:underline">
              Szukaj w serwisie
            </RouterLink>
          </div>
          <CategoryFilter :selected="selectedCategory" :categories="categoryOptions" @select="selectedCategory = $event" />
          <div v-if="isLoading" class="space-y-3">
            <AppSkeleton v-for="index in 3" :key="index" :lines="3" />
          </div>
          <StatePanel
            v-else-if="isError"
            variant="error"
            title="Nie udało się pobrać materiałów"
            description="Sprawdź połączenie i spróbuj ponownie."
            action-label="Spróbuj ponownie"
            @action="refetch()"
          />
          <StatePanel
            v-else-if="filtered.length === 0"
            title="Brak materiałów w tej kategorii"
            description="Wybierz inną kategorię albo zobacz wszystkie najnowsze wpisy."
            action-label="Pokaż wszystko"
            @action="selectedCategory = 'all'"
          />
          <div v-else v-reveal class="space-y-3">
            <IncidentCard v-for="incident in filtered" :key="incident.id" :incident="incident" />
          </div>
        </div>

        <aside class="space-y-6">
          <section class="rounded-2xl border bg-card p-5 shadow-sm">
            <h2 class="mb-3 flex items-center gap-2 text-base font-black tracking-tight">
              <TrendingUp class="h-4 w-4 text-primary" /> Najpopularniejsze
            </h2>
            <ol class="space-y-3">
              <li v-for="(incident, index) in mostRead" :key="incident.id">
                <RouterLink :to="`/artykuly/${incident.slug}`" class="group flex gap-3">
                  <span class="text-lg font-black text-primary/30 group-hover:text-primary">{{ index + 1 }}</span>
                  <span class="line-clamp-2 text-sm font-semibold leading-snug group-hover:text-primary">
                    {{ incident.title }}
                  </span>
                </RouterLink>
              </li>
            </ol>
          </section>

          <section class="rounded-2xl border bg-card p-5 shadow-sm">
            <h2 class="mb-3 flex items-center gap-2 text-base font-black tracking-tight">
              <Clock class="h-4 w-4 text-primary" /> Najnowsze
            </h2>
            <ul class="space-y-3">
              <li v-for="incident in latest" :key="incident.id" class="border-b pb-3 last:border-0 last:pb-0">
                <RouterLink :to="`/artykuly/${incident.slug}`" class="group block">
                  <span class="block text-xs font-bold uppercase tracking-wide text-primary">{{ incident.category }}</span>
                  <span class="mt-1 line-clamp-2 block text-sm font-semibold leading-snug group-hover:text-primary">
                    {{ incident.title }}
                  </span>
                </RouterLink>
              </li>
            </ul>
          </section>

          <section class="brand-banner rounded-2xl p-5">
            <h2 class="brand-banner-title text-base font-black tracking-tight">Dodaj ogłoszenie</h2>
            <p class="brand-banner-text mt-1 text-sm">Dotrzyj do kupujących w całej Polsce — bez prowizji.</p>
            <AppButton to="/ads/new" class="mt-3 w-full rounded-xl bg-white text-primary hover:bg-white/90">
              Dodaj ogłoszenie
            </AppButton>
          </section>
        </aside>
      </div>
    </div>
  </div>
</template>
