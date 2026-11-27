<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { fetchSeries, fetchSeriesDetail, subscribeSeries, unsubscribeSeries } from "@/api/series.api";
import type { Series, SeriesDetail } from "@/api/series.api";
import AudioPlayer from "@/components/public/AudioPlayer.vue";
import Breadcrumbs from "@/components/layout/Breadcrumbs.vue";
import { useSeo } from "@/composables/useSeo";
import { useAuthStore } from "@/stores/auth";
import { formatDateOnly } from "@/lib/format";

const props = defineProps<{ slug?: string }>();

const route = useRoute();
const router = useRouter();
const auth = useAuthStore();

const items = ref<Series[]>([]);
const detail = ref<SeriesDetail | null>(null);
const loading = ref(true);
const error = ref("");
const saving = ref(false);

const slug = computed(() => props.slug ?? String(route.params.slug ?? ""));
const kindLabel = computed(() => (detail.value?.kind === "AUDIO" ? "Podcast" : "Wideo"));

useSeo({
  title: computed(() => (detail.value ? `${detail.value.title} — ${kindLabel.value}` : "Programy i podcasty")),
  description: computed(() => detail.value?.description ?? "Programy redakcyjne Panoramy Kraju: odcinki wideo i podcasty."),
});

async function load(): Promise<void> {
  loading.value = true;
  error.value = "";
  try {
    if (slug.value) {
      detail.value = await fetchSeriesDetail(slug.value);
      return;
    }
    items.value = await fetchSeries();
  } catch {
    error.value = "Nie udało się wczytać programów.";
  } finally {
    loading.value = false;
  }
}

async function toggleSubscription(): Promise<void> {
  if (!detail.value) return;
  if (!auth.isAuthenticated) {
    await router.push({ path: "/login", query: { redirect: route.fullPath } });
    return;
  }

  const token = auth.token;
  if (!token) return;

  saving.value = true;
  try {
    const response = detail.value.subscribed
      ? await unsubscribeSeries(token, detail.value.slug)
      : await subscribeSeries(token, detail.value.slug, auth.user?.email);
    detail.value.subscribed = response.subscribed;
    detail.value.subscribers = response.subscribers;
  } catch {
    error.value = "Nie udało się zapisać subskrypcji.";
  } finally {
    saving.value = false;
  }
}

onMounted(load);
watch(slug, load);
</script>

<template>
  <div class="mx-auto w-full max-w-5xl px-4 py-8">
    <Breadcrumbs :items="detail
      ? [{ label: 'Programy', to: '/programy' }, { label: detail.title }]
      : [{ label: 'Programy' }]" />

    <p v-if="loading" class="py-16 text-center text-slate-500">Wczytywanie…</p>
    <div v-else-if="error" class="py-16 text-center">
      <p class="text-rose-600">{{ error }}</p>
      <button type="button" class="mt-3 rounded-lg border px-4 py-2 text-sm font-semibold" @click="load">
        Spróbuj ponownie
      </button>
    </div>

    <template v-else-if="detail">
      <header class="mb-8 flex flex-wrap items-start gap-4">
        <img
          v-if="detail.coverUrl"
          :src="detail.coverUrl"
          :alt="`Okładka programu ${detail.title}`"
          class="h-24 w-24 rounded-xl object-cover"
          loading="lazy"
        />
        <div class="min-w-0 flex-1">
          <h1 class="text-3xl font-bold text-slate-900 dark:text-slate-100">{{ detail.title }}</h1>
          <p class="mt-2 max-w-2xl text-slate-600 dark:text-slate-300">{{ detail.description }}</p>
          <p class="mt-2 text-sm text-slate-500">
            {{ kindLabel }} · {{ detail.episodeCount }} odcinków · {{ detail.subscribers }} subskrybentów
          </p>
        </div>
        <button
          type="button"
          class="rounded-lg bg-sky-600 px-4 py-2 text-sm font-semibold text-white transition hover:bg-sky-700 disabled:opacity-60"
          :disabled="saving"
          @click="toggleSubscription"
        >
          {{ detail.subscribed ? "Przestań obserwować" : "Obserwuj program" }}
        </button>
      </header>

      <ol class="space-y-4">
        <li
          v-for="episode in detail.episodes"
          :key="episode.id"
          class="rounded-xl border border-slate-200 p-4 dark:border-slate-700"
        >
          <div class="flex flex-wrap items-baseline justify-between gap-2">
            <h2 class="text-lg font-semibold text-slate-900 dark:text-slate-100">{{ episode.title }}</h2>
            <time class="text-sm text-slate-500" :datetime="episode.publishedAt">
              {{ formatDateOnly(episode.publishedAt) }}
            </time>
          </div>
          <p v-if="episode.summary" class="mt-1 text-sm text-slate-600 dark:text-slate-300">
            {{ episode.summary }}
          </p>

          <AudioPlayer
            v-if="episode.mediaUrl && episode.mediaKind === 'AUDIO'"
            class="mt-3"
            :track="{ id: episode.id, title: episode.title, src: episode.mediaUrl }"
          />
          <video
            v-else-if="episode.mediaUrl"
            class="mt-3 w-full rounded-lg"
            :src="episode.mediaUrl"
            :poster="detail.coverUrl ?? undefined"
            controls
            preload="metadata"
            :title="episode.title"
          >
            {{ episode.title }}
          </video>
        </li>
      </ol>

      <p v-if="!detail.episodes.length" class="py-8 text-center text-slate-500">
        Ten program nie ma jeszcze opublikowanych odcinków.
      </p>
    </template>

    <template v-else>
      <h1 class="mb-6 text-3xl font-bold text-slate-900 dark:text-slate-100">Programy i podcasty</h1>
      <ul class="grid gap-4 sm:grid-cols-2">
        <li v-for="item in items" :key="item.id">
          <RouterLink
            :to="`/programy/${item.slug}`"
            class="block h-full rounded-xl border border-slate-200 p-4 transition hover:border-sky-500 dark:border-slate-700"
          >
            <p class="text-xs uppercase tracking-wide text-sky-600">
              {{ item.kind === "AUDIO" ? "Podcast" : "Wideo" }}
            </p>
            <h2 class="mt-1 text-lg font-semibold text-slate-900 dark:text-slate-100">{{ item.title }}</h2>
            <p class="mt-1 line-clamp-2 text-sm text-slate-600 dark:text-slate-300">{{ item.description }}</p>
            <p class="mt-2 text-xs text-slate-500">{{ item.episodeCount }} odcinków</p>
          </RouterLink>
        </li>
      </ul>
      <p v-if="!items.length" class="py-8 text-center text-slate-500">Brak opublikowanych programów.</p>
    </template>
  </div>
</template>
