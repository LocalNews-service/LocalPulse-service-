<script setup lang="ts">
import { ref, watch } from "vue";
import { Loader2, Search, X } from "lucide-vue-next";
import { searchPosts } from "@/api/posts.api";
import { sampleIncidents, getSeverityColor, getSeverityLabel, formatTimeAgo } from "@/data/sample-incidents";
import type { Post } from "@/types";
import pl from "@/i18n/pl";

const props = defineProps<{ open: boolean }>();
const emit = defineEmits<{ "update:open": [value: boolean] }>();

const query = ref("");
const results = ref<Post[]>([]);
const loading = ref(false);
const searched = ref(false);
let debounce: ReturnType<typeof setTimeout> | undefined;

async function runSearch(term: string): Promise<void> {
  if (term.trim().length < 2) {
    results.value = [];
    searched.value = false;
    return;
  }

  loading.value = true;
  searched.value = true;

  try {
    results.value = await searchPosts(term.trim());
  } catch {
    const lower = term.toLowerCase();
    results.value = sampleIncidents
      .filter(
        (incident) =>
          incident.title.toLowerCase().includes(lower) ||
          incident.content.toLowerCase().includes(lower) ||
          incident.location.toLowerCase().includes(lower),
      )
      .map((incident) => ({
        id: incident.id,
        slug: incident.slug,
        title: incident.title,
        summary: incident.summary,
        content: incident.content,
        category: incident.category,
        categorySlug: incident.category,
        localityTags: [],
        localitySlugs: [],
        severity: incident.severity,
        location: incident.location,
        coordinates: incident.coordinates,
        timestamp: incident.timestamp.toISOString(),
        imageUrl: incident.imageUrl,
        isBreaking: incident.isBreaking,
        isLive: incident.isLive,
        views: incident.views,
        comments: incident.comments,
        timeline: incident.timeline ?? [],
      }));
  } finally {
    loading.value = false;
  }
}

watch(query, (value) => {
  clearTimeout(debounce);
  debounce = setTimeout(() => void runSearch(value), 250);
});

watch(
  () => props.open,
  (open) => {
    if (!open) {
      query.value = "";
      results.value = [];
      searched.value = false;
    }
  },
);

function close(): void {
  emit("update:open", false);
}
</script>

<template>
  <Teleport to="body">
    <div v-if="props.open" class="fixed inset-0 z-[100] flex items-start justify-center bg-black/50 p-4 pt-24" @click.self="close">
      <div class="w-full max-w-lg rounded-lg border bg-background shadow-lg">
        <div class="relative p-4 pb-2">
          <Search class="absolute left-7 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
          <input
            v-model="query"
            type="text"
            :placeholder="pl.search.placeholder"
            class="flex h-10 w-full rounded-md border border-input bg-background py-2 pl-9 pr-9 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            autofocus
            data-testid="search-input"
          />
          <button v-if="query" type="button" class="absolute right-7 top-1/2 -translate-y-1/2" @click="query = ''">
            <X class="h-4 w-4 text-muted-foreground" />
          </button>
        </div>

        <div class="max-h-80 overflow-y-auto px-2 pb-3">
          <div v-if="loading" class="flex items-center gap-2 p-3 text-sm text-muted-foreground">
            <Loader2 class="h-4 w-4 animate-spin" />
            {{ pl.search.searching }}
          </div>
          <div v-else-if="searched && results.length === 0" class="p-3">
            <p class="font-semibold">{{ pl.search.noResults }}</p>
            <p class="text-sm text-muted-foreground">{{ pl.search.noResultsDesc }}</p>
          </div>
          <RouterLink
            v-for="item in results"
            :key="item.id"
            :to="`/artykuly/${item.slug}`"
            class="flex flex-col gap-1 rounded-md p-2 hover:bg-accent"
            @click="close"
          >
            <div class="flex items-center gap-2">
              <span :class="['rounded px-1.5 py-0.5 text-[10px] font-bold', getSeverityColor(item.severity)]">
                {{ getSeverityLabel(item.severity).toUpperCase() }}
              </span>
              <span class="text-xs text-muted-foreground">{{ formatTimeAgo(item.timestamp) }}</span>
            </div>
            <span class="text-sm font-semibold leading-snug">{{ item.title }}</span>
            <span class="text-xs text-muted-foreground">{{ item.location }}</span>
          </RouterLink>
        </div>
      </div>
    </div>
  </Teleport>
</template>
