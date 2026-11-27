<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted } from "vue";
import { useRoute } from "vue-router";
import { useQuery } from "@tanstack/vue-query";
import { ArrowLeft, MapPin } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import IncidentCard from "@/components/public/IncidentCard.vue";
import CategoryFilter from "@/components/public/CategoryFilter.vue";
import { fetchCategories, fetchLocality, fetchPosts } from "@/api/posts.api";
import { toIncident } from "@/lib/incident";
import { saveListState } from "@/lib/list-state";
import { useSeo } from "@/composables/useSeo";
import pl from "@/i18n/pl";

const route = useRoute();
const slug = computed(() => String(route.params.slug ?? ""));

const { data: categories } = useQuery({ queryKey: ["categories"], queryFn: fetchCategories });

const { data: locality, isError: localityError, isFetched: localityFetched } = useQuery({
  queryKey: ["locality", slug],
  queryFn: () => fetchLocality(slug.value),
  retry: false,
});

const incidentCategory = computed(() =>
  categories.value?.find((entry) => entry.id !== "all" && entry.slug === slug.value),
);

const isLocality = computed(() => Boolean(locality.value));
const isIncidentCategory = computed(() => Boolean(incidentCategory.value) && localityFetched.value && localityError.value);
const isKnown = computed(() => isLocality.value || isIncidentCategory.value);
const showNotFound = computed(() => localityFetched.value && !isLocality.value && !isIncidentCategory.value);
const isResolving = computed(() => !localityFetched.value && !incidentCategory.value);

const pageTitle = computed(() =>
  isLocality.value ? locality.value!.label : isIncidentCategory.value ? incidentCategory.value!.label : slug.value,
);

useSeo({
  title: pageTitle.value,
  description: isLocality.value
    ? `Najnowsze wiadomości i zdarzenia z ${pageTitle.value} i okolic.`
    : `Artykuły w kategorii ${pageTitle.value}.`,
  type: "website",
});

onMounted(() => {
  window.addEventListener("scroll", onListScroll, { passive: true });
});

onBeforeUnmount(() => {
  window.removeEventListener("scroll", onListScroll);
});

function onListScroll(): void {
  saveListState(route.fullPath, window.scrollY);
}

const { data: posts, isLoading } = useQuery({
  queryKey: ["posts", slug, isLocality.value ? "locality" : "category"],
  queryFn: () =>
    isLocality.value
      ? fetchPosts({ locality: slug.value })
      : fetchPosts({ category: incidentCategory.value!.id }),
  enabled: isKnown,
});

const list = computed(() => (posts.value ?? []).map(toIncident));

const categoryOptions = computed(() =>
  categories.value && categories.value.length > 0
    ? categories.value.map((entry) => ({ id: entry.id, slug: entry.slug, label: entry.label }))
    : undefined,
);
</script>

<template>
  <main class="container flex-1 py-6">
    <div v-if="isResolving" class="py-16">
      <p class="text-sm text-muted-foreground">Ładowanie kategorii…</p>
    </div>

    <div v-else-if="showNotFound" class="py-16 text-center">
      <h1 class="mb-4 text-2xl font-black">Nie znaleziono kategorii</h1>
      <p class="mb-6 text-muted-foreground">Strona /kategoria/{{ slug }} nie istnieje.</p>
      <AppButton to="/categories">{{ pl.nav.category }}</AppButton>
    </div>

    <template v-else>
      <RouterLink
        :to="isLocality ? '/categories' : '/'"
        class="mb-6 inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
      >
        <ArrowLeft class="h-4 w-4" />
        {{ isLocality ? pl.nav.category : pl.nav.home }}
      </RouterLink>

      <div class="mb-6 flex items-center gap-3">
        <div v-if="isLocality" class="flex h-12 w-12 items-center justify-center rounded-xl bg-alert/10">
          <MapPin class="h-6 w-6 text-alert" />
        </div>
        <div>
          <h1 class="text-2xl font-black md:text-4xl">{{ pageTitle }}</h1>
          <p class="mt-1 text-sm text-muted-foreground">
            {{
              isLocality
                ? `Automatycznie przypisane artykuły z tagiem ${pageTitle.toLowerCase()}`
                : `Filtr: ${pageTitle}`
            }}
          </p>
        </div>
      </div>

      <div v-if="!isLocality" class="mb-6">
        <CategoryFilter :selected="incidentCategory!.id" :categories="categoryOptions" />
      </div>

      <div class="mx-auto max-w-4xl space-y-3">
        <p v-if="isLoading" class="text-sm text-muted-foreground">Ładowanie artykułów…</p>
        <p
          v-else-if="list.length === 0"
          class="rounded-xl border bg-card p-8 text-center text-sm text-muted-foreground"
        >
          Brak artykułów w tej kategorii. Nowe posty z lokalizacją lub tagiem „{{ pageTitle }}” pojawią się tutaj
          automatycznie.
        </p>
        <IncidentCard v-for="incident in list" :key="incident.id" :incident="incident" />
      </div>
    </template>
  </main>
</template>
