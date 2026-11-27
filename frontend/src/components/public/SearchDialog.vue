<script setup lang="ts">
import { ref, watch } from "vue";
import { useRouter } from "vue-router";
import { useQuery } from "@tanstack/vue-query";
import { Building2, Loader2, Search, Store, X } from "lucide-vue-next";
import { searchAll, searchSuggest, type SearchHit } from "@/api/search.api";
import pl from "@/i18n/pl";

const props = defineProps<{ open: boolean }>();
const emit = defineEmits<{ "update:open": [value: boolean] }>();

const router = useRouter();
const query = ref("");
const submitted = ref("");
const active = ref(0);
let debounce: ReturnType<typeof setTimeout> | undefined;

const phrase = ref("");

watch(query, (value) => {
  clearTimeout(debounce);
  debounce = setTimeout(() => {
    phrase.value = value.trim();
  }, 200);
});

const suggestions = useQuery({
  queryKey: ["search-suggest", phrase],
  queryFn: () => searchSuggest(phrase.value),
  enabled: () => props.open && phrase.value.length >= 2,
  retry: false,
});

const results = useQuery({
  queryKey: ["search", submitted],
  queryFn: () => searchAll(submitted.value),
  enabled: () => submitted.value.length >= 2,
  retry: false,
});

const groups = ref<{ key: string; label: string; items: SearchHit[] }[]>([]);

watch(
  () => results.data.value,
  (value) => {
    groups.value = [
      { key: "posts", label: "Artykuły", items: value?.posts ?? [] },
      { key: "ads", label: "Ogłoszenia", items: value?.ads ?? [] },
      { key: "businesses", label: "Firmy", items: value?.businesses ?? [] },
    ].filter((group) => group.items.length > 0);
    active.value = 0;
  },
);

const flat = ref<SearchHit[]>([]);
watch(groups, (value) => {
  flat.value = value.flatMap((group) => group.items);
});

function go(term: string): void {
  const clean = term.trim();
  if (clean.length < 2) return;
  submitted.value = clean;
  clearTimeout(debounce);
  phrase.value = clean;
  void router.push({ path: "/szukaj", query: { q: clean } });
  close();
}

function open(hit: SearchHit): void {
  void router.push(hit.url);
  close();
}

function onKeydown(event: KeyboardEvent): void {
  if (event.key === "ArrowDown") {
    event.preventDefault();
    active.value = Math.min(active.value + 1, Math.max(flat.value.length - 1, 0));
  }
  if (event.key === "ArrowUp") {
    event.preventDefault();
    active.value = Math.max(active.value - 1, 0);
  }
  if (event.key === "Enter") {
    event.preventDefault();
    const hit = flat.value[active.value];
    if (hit) open(hit);
    else go(query.value);
  }
  if (event.key === "Escape") close();
}

watch(
  () => props.open,
  (open) => {
    if (!open) {
      query.value = "";
      phrase.value = "";
      submitted.value = "";
      groups.value = [];
    }
  },
);

function close(): void {
  emit("update:open", false);
}

function hitIcon(hit: SearchHit) {
  if (hit.type === "ad") return Store;
  if (hit.type === "business") return Building2;
  return Search;
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="props.open"
      class="fixed inset-0 z-[100] flex items-start justify-center bg-black/50 p-4 pt-24"
      @click.self="close"
    >
      <div class="w-full max-w-2xl overflow-hidden rounded-2xl border bg-background shadow-2xl">
        <form class="relative border-b p-4" @submit.prevent="go(query)">
          <Search class="absolute left-7 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
          <input
            v-model="query"
            type="text"
            :placeholder="pl.search.placeholder"
            class="flex h-11 w-full rounded-xl border border-input bg-background py-2 pl-10 pr-10 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            autofocus
            data-testid="search-input"
            @keydown="onKeydown"
          />
          <button
            v-if="query"
            type="button"
            class="absolute right-7 top-1/2 -translate-y-1/2"
            aria-label="Wyczyść"
            @click="query = ''"
          >
            <X class="h-4 w-4 text-muted-foreground" />
          </button>
        </form>

        <div class="max-h-[60vh] overflow-y-auto p-2">
          <div v-if="results.isFetching.value" class="flex items-center gap-2 p-3 text-sm text-muted-foreground">
            <Loader2 class="h-4 w-4 animate-spin" />
            {{ pl.search.searching }}
          </div>

          <div v-else-if="flat.length === 0" class="p-3">
            <div v-if="(suggestions.data.value ?? []).length" class="mb-3">
              <p class="mb-1 px-2 text-xs font-bold uppercase tracking-wide text-muted-foreground">Podpowiedzi</p>
              <button
                v-for="item in suggestions.data.value"
                :key="item"
                type="button"
                class="flex w-full items-center gap-2 rounded-lg px-2 py-2 text-left text-sm hover:bg-accent"
                @click="go(item)"
              >
                <Search class="h-4 w-4 text-muted-foreground" />
                {{ item }}
              </button>
            </div>
            <div v-else-if="submitted.length >= 2">
              <p class="font-semibold">{{ pl.search.noResults }}</p>
              <p class="text-sm text-muted-foreground">{{ pl.search.noResultsDesc }}</p>
            </div>
            <p v-else class="text-sm text-muted-foreground">
              Szukaj artykułów, ogłoszeń i firm — wpisz co najmniej 2 znaki.
            </p>
          </div>

          <template v-else>
            <div v-for="group in groups" :key="group.key" class="mb-2">
              <p class="px-2 py-1 text-xs font-bold uppercase tracking-wide text-muted-foreground">
                {{ group.label }} ({{ group.items.length }})
              </p>
              <button
                v-for="hit in group.items"
                :key="hit.id"
                type="button"
                class="flex w-full items-start gap-3 rounded-lg px-2 py-2 text-left hover:bg-accent"
                :class="flat.indexOf(hit) === active ? 'bg-accent' : ''"
                @click="open(hit)"
              >
                <component :is="hitIcon(hit)" class="mt-0.5 h-4 w-4 shrink-0 text-primary" />
                <span class="min-w-0 flex-1">
                  <span class="block truncate text-sm font-semibold">{{ hit.title }}</span>
                  <span class="block truncate text-xs text-muted-foreground">
                    {{ [hit.subtitle, hit.city, hit.price].filter(Boolean).join(" · ") }}
                  </span>
                </span>
              </button>
            </div>
            <button
              type="button"
              class="w-full rounded-lg px-2 py-2 text-left text-sm font-semibold text-primary hover:bg-accent"
              @click="go(query)"
            >
              Zobacz wszystkie wyniki dla „{{ query }}”
            </button>
          </template>
        </div>
      </div>
    </div>
  </Teleport>
</template>
