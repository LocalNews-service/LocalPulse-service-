<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { fetchPersonalFeed, resetPersonalization, trackCategory } from "@/api/series.api";
import type { PersonalFeed } from "@/api/series.api";
import Breadcrumbs from "@/components/layout/Breadcrumbs.vue";
import { useSeo } from "@/composables/useSeo";
import { formatDateOnly } from "@/lib/format";
import { visitorId } from "@/lib/visitor";

const feed = ref<PersonalFeed | null>(null);
const loading = ref(true);
const error = ref("");
const resetting = ref(false);

const categoryLabels = computed(() => feed.value?.categories ?? []);

useSeo({
  title: "Dla Ciebie",
  description: "Najnowsze materiały z kategorii, które czytasz najczęściej. Bez śledzenia między witrynami.",
});

async function load(): Promise<void> {
  loading.value = true;
  error.value = "";
  try {
    feed.value = await fetchPersonalFeed(visitorId());
  } catch {
    error.value = "Nie udało się wczytać propozycji.";
  } finally {
    loading.value = false;
  }
}

async function reset(): Promise<void> {
  resetting.value = true;
  try {
    await resetPersonalization(visitorId());
    await load();
  } catch {
    error.value = "Nie udało się wyczyścić historii.";
  } finally {
    resetting.value = false;
  }
}

function remember(categorySlug: string): void {
  void trackCategory(categorySlug, visitorId()).catch(() => undefined);
}

onMounted(load);
</script>

<template>
  <div class="mx-auto w-full max-w-4xl px-4 py-8">
    <Breadcrumbs :items="[{ label: 'Dla Ciebie' }]" />

    <header class="mb-6">
      <h1 class="text-3xl font-bold text-slate-900 dark:text-slate-100">Dla Ciebie</h1>
      <p class="mt-2 text-slate-600 dark:text-slate-300">
        Wybór na podstawie kategorii, które otwierasz. Liczymy je tylko na tym urządzeniu i tylko w tej witrynie.
      </p>
      <div v-if="categoryLabels.length" class="mt-3 flex flex-wrap items-center gap-2">
        <span class="text-sm text-slate-500">Twoje kategorie:</span>
        <span
          v-for="label in categoryLabels"
          :key="label"
          class="rounded-full bg-sky-50 px-3 py-1 text-sm text-sky-700 dark:bg-sky-900/40 dark:text-sky-200"
        >
          {{ label }}
        </span>
        <button
          type="button"
          class="ml-auto text-sm text-slate-500 underline hover:text-slate-700 disabled:opacity-50"
          :disabled="resetting"
          @click="reset"
        >
          Wyczyść historię
        </button>
      </div>
    </header>

    <p v-if="loading" class="py-12 text-center text-slate-500">Wczytywanie…</p>
    <div v-else-if="error" class="rounded-xl border border-dashed border-slate-300 p-8 text-center dark:border-slate-600">
      <p class="text-rose-600">{{ error }}</p>
      <button type="button" class="mt-3 rounded-lg border px-4 py-2 text-sm font-semibold" @click="load">
        Spróbuj ponownie
      </button>
    </div>
    <p v-else-if="!feed?.personalized" class="rounded-xl border border-dashed border-slate-300 p-8 text-center text-slate-600 dark:border-slate-600 dark:text-slate-300">
      Nie mamy jeszcze z czego ułożyć propozycji. Przeczytaj kilka artykułów, a wróć tutaj.
    </p>

    <ul v-else class="divide-y divide-slate-200 dark:divide-slate-700">
      <li v-for="item in feed.data" :key="item.slug" class="py-4">
        <RouterLink :to="`/artykul/${item.slug}`" class="group block" @click="remember(item.categorySlug)">
          <h2 class="text-lg font-semibold text-slate-900 group-hover:text-sky-700 dark:text-slate-100">
            {{ item.title }}
          </h2>
          <p class="mt-1 line-clamp-2 text-sm text-slate-600 dark:text-slate-300">{{ item.summary }}</p>
          <p class="mt-2 text-xs text-slate-500">
            {{ item.category }} · {{ formatDateOnly(item.publishedAt) }}
          </p>
        </RouterLink>
      </li>
    </ul>
  </div>
</template>
