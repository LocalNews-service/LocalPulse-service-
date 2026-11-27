<script setup lang="ts">
import { computed, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { keepPreviousData, useQuery } from "@tanstack/vue-query";
import { Loader2, Search, Store } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import AppInput from "@/components/ui/AppInput.vue";
import BusinessCard from "@/components/directory/BusinessCard.vue";
import DirectoryMap from "@/components/directory/DirectoryMap.vue";
import { fetchDirectory, fetchDirectoryCategories } from "@/api/directory.api";

const route = useRoute();
const router = useRouter();

const search = ref(typeof route.query.q === "string" ? route.query.q : "");
const category = ref(typeof route.query.category === "string" ? route.query.category : "");
const city = ref(typeof route.query.city === "string" ? route.query.city : "");
const page = ref(Number(route.query.page ?? 1) || 1);

const categories = useQuery({
  queryKey: ["directory-categories"],
  queryFn: fetchDirectoryCategories,
  staleTime: 300_000,
});

const listing = useQuery({
  queryKey: computed(() => ["directory", { q: search.value, category: category.value, city: city.value, page: page.value }]),
  queryFn: () =>
    fetchDirectory({
      q: search.value || undefined,
      category: category.value || undefined,
      city: city.value || undefined,
      page: page.value,
    }),
  placeholderData: keepPreviousData,
  staleTime: 30_000,
});

const businesses = computed(() => listing.data.value?.data ?? []);
const pagination = computed(() => listing.data.value?.pagination);

function syncRoute(): void {
  const query: Record<string, string> = {};
  if (search.value) query.q = search.value;
  if (category.value) query.category = category.value;
  if (city.value) query.city = city.value;
  if (page.value > 1) query.page = String(page.value);
  void router.replace({ query });
}

function applyFilters(): void {
  page.value = 1;
  syncRoute();
}

function pickCategory(value: string): void {
  category.value = category.value === value ? "" : value;
  applyFilters();
}

function pickCity(value: string): void {
  city.value = value;
  applyFilters();
}

function reset(): void {
  search.value = "";
  category.value = "";
  city.value = "";
  applyFilters();
}

function goToPage(next: number): void {
  page.value = next;
  syncRoute();
  window.scrollTo({ top: 0, behavior: "smooth" });
}
</script>

<template>
  <div class="container py-8">
    <header class="mb-6 max-w-3xl">
      <h1 class="text-3xl font-black md:text-4xl">Katalog firm</h1>
      <p class="mt-2 text-muted-foreground">
        Godziny otwarcia, oceny i nawigacja do lokalnych firm. Zadzwoń albo ruszaj w drogę jednym kliknięciem.
      </p>
    </header>

    <form class="mb-4 flex flex-col gap-2 sm:flex-row" @submit.prevent="applyFilters">
      <div class="relative flex-1">
        <Search class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
        <AppInput
          v-model="search"
          class="pl-9"
          placeholder="Nazwa, usługa albo adres"
          aria-label="Szukaj firmy"
          data-testid="directory-search"
        />
      </div>
      <AppButton type="submit">Szukaj</AppButton>
      <AppButton v-if="search || category || city" type="button" variant="outline" @click="reset">Wyczyść</AppButton>
    </form>

    <div class="mb-6 flex flex-wrap gap-2">
      <button
        v-for="item in categories.data.value ?? []"
        :key="item.value"
        type="button"
        class="rounded-full border px-3 py-1.5 text-sm font-semibold transition-colors"
        :class="category === item.value ? 'border-primary bg-primary text-primary-foreground' : 'hover:bg-muted'"
        @click="pickCategory(item.value)"
      >
        {{ item.label }}
        <span class="ml-1 text-xs opacity-70">{{ item.count }}</span>
      </button>
    </div>

    <div class="grid gap-6 lg:grid-cols-[1fr_380px]">
      <section>
        <p v-if="listing.isLoading.value" class="flex items-center gap-2 text-sm text-muted-foreground">
          <Loader2 class="h-4 w-4 animate-spin" aria-hidden="true" />
          Ładuję firmy…
        </p>

        <div v-else-if="listing.isError.value" class="rounded-3xl border border-dashed p-10 text-center">
          <h2 class="text-lg font-black">Nie udało się wczytać firm</h2>
          <p class="mt-2 text-sm text-muted-foreground">Sprawdź połączenie i spróbuj ponownie.</p>
          <AppButton class="mt-4" variant="outline" @click="listing.refetch()">Spróbuj ponownie</AppButton>
        </div>

        <div v-else-if="!businesses.length" class="rounded-3xl border border-dashed p-10 text-center">
          <Store class="mx-auto mb-3 h-9 w-9 text-muted-foreground" aria-hidden="true" />
          <h2 class="text-lg font-black">Nic nie znaleźliśmy</h2>
          <p class="mt-2 text-sm text-muted-foreground">Zmień frazę albo wyczyść filtry.</p>
          <AppButton class="mt-4" variant="outline" @click="reset">Wyczyść filtry</AppButton>
        </div>

        <div v-else class="grid gap-4 sm:grid-cols-2">
          <BusinessCard v-for="business in businesses" :key="business.id" :business="business" />
        </div>

        <nav v-if="pagination && pagination.totalPages > 1" class="mt-6 flex items-center justify-center gap-2">
          <AppButton
            variant="outline"
            :disabled="page <= 1"
            @click="goToPage(page - 1)"
          >
            Poprzednia
          </AppButton>
          <span class="text-sm text-muted-foreground">{{ page }} / {{ pagination.totalPages }}</span>
          <AppButton
            variant="outline"
            :disabled="page >= pagination.totalPages"
            @click="goToPage(page + 1)"
          >
            Następna
          </AppButton>
        </nav>
      </section>

      <aside class="space-y-4">
        <DirectoryMap @select="pickCity" />
        <div class="rounded-2xl border bg-card p-5 shadow-sm">
          <h2 class="font-black">Masz firmę w regionie?</h2>
          <p class="mt-1 text-sm text-muted-foreground">Wpis jest bezpłatny, trafia do moderacji w 24 h.</p>
          <AppButton class="mt-3" block to="/user/business/new">Dodaj wpis</AppButton>
        </div>
      </aside>
    </div>
  </div>
</template>
