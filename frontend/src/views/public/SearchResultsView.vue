<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useQuery } from "@tanstack/vue-query";
import { Building2, Search as SearchIcon, Store } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import { searchAll, type SearchHit } from "@/api/search.api";
import { useSeo } from "@/composables/useSeo";

const route = useRoute();
const router = useRouter();

const phrase = computed(() => String(route.query.q ?? "").trim());
const tab = ref<"all" | "posts" | "ads" | "businesses">("all");
const draft = ref(phrase.value);

watch(phrase, (value) => {
  draft.value = value;
});

const { data, isFetching, isError, refetch } = useQuery({
  queryKey: computed(() => ["search", phrase.value]),
  queryFn: () => searchAll(phrase.value),
  enabled: computed(() => phrase.value.length >= 2),
  retry: false,
});

const groups = computed(() => [
  { key: "posts" as const, label: "Artykuły", icon: SearchIcon, items: data.value?.posts ?? [] },
  { key: "ads" as const, label: "Ogłoszenia", icon: Store, items: data.value?.ads ?? [] },
  { key: "businesses" as const, label: "Firmy", icon: Building2, items: data.value?.businesses ?? [] },
]);

const visible = computed(() => (tab.value === "all" ? groups.value : groups.value.filter((g) => g.key === tab.value)));
const total = computed(() => data.value?.total ?? 0);

useSeo({
  title: computed(() => (phrase.value ? `Szukaj: ${phrase.value}` : "Szukaj w serwisie")),
  description: computed(
    () => `Wyniki wyszukiwania „${phrase.value}” — artykuły, ogłoszenia i firmy z całej Polski.`,
  ),
  url: computed(() => `/szukaj?q=${encodeURIComponent(phrase.value)}`),
  noindex: true,
});

function submit(): void {
  const clean = draft.value.trim();
  if (clean.length < 2) return;
  void router.push({ path: "/szukaj", query: { q: clean } });
}

function open(hit: SearchHit): void {
  void router.push(hit.url);
}
</script>

<template>
  <div class="container py-8">
    <form class="mb-6 flex flex-col gap-3 sm:flex-row" @submit.prevent="submit">
      <div class="relative flex-1">
        <SearchIcon class="absolute left-4 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
        <input
          v-model="draft"
          type="search"
          placeholder="Szukaj artykułów, ogłoszeń i firm"
          class="h-12 w-full rounded-xl border border-input bg-card pl-11 pr-4 text-base focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          aria-label="Szukaj w serwisie"
        />
      </div>
      <AppButton type="submit" size="lg" class="rounded-xl">Szukaj</AppButton>
    </form>

    <h1 class="text-2xl font-black tracking-tight md:text-3xl">
      <template v-if="phrase">Wyniki dla „{{ phrase }}”</template>
      <template v-else>Szukaj w serwisie</template>
    </h1>
    <p class="mt-2 text-sm text-muted-foreground">
      <template v-if="phrase && !isFetching">
        Znaleziono {{ total }} wyników: artykuły, ogłoszenia i firmy.
      </template>
      <template v-else-if="!phrase">Wpisz co najmniej 2 znaki, żeby zobaczyć wyniki.</template>
      <template v-else>Szukam…</template>
    </p>

    <div v-if="phrase && total > 0" class="mt-5 flex flex-wrap gap-2">
      <button
        v-for="option in [
          { key: 'all', label: 'Wszystko' },
          ...groups.map((g) => ({ key: g.key, label: g.label })),
        ]"
        :key="option.key"
        type="button"
        class="rounded-full border px-3 py-1.5 text-sm font-semibold transition-colors"
        :class="tab === option.key ? 'border-primary bg-primary text-primary-foreground' : 'hover:border-primary/40 hover:text-primary'"
        @click="tab = option.key as typeof tab"
      >
        {{ option.label }}
      </button>
    </div>

    <div v-if="isError" class="mt-8 rounded-2xl border bg-card p-6">
      <p class="font-semibold">Nie udało się pobrać wyników.</p>
      <AppButton class="mt-3" variant="outline" @click="refetch()">Spróbuj ponownie</AppButton>
    </div>

    <div v-else-if="phrase && !isFetching && total === 0" class="mt-8 rounded-2xl border bg-card p-6">
      <p class="font-semibold">Brak wyników dla „{{ phrase }}”.</p>
      <p class="mt-1 text-sm text-muted-foreground">
        Sprawdź pisownię, użyj krótszego hasła albo przejrzyj
        <RouterLink to="/ads" class="font-semibold text-primary">ogłoszenia</RouterLink>
        i
        <RouterLink to="/katalog-firm" class="font-semibold text-primary">katalog firm</RouterLink>.
      </p>
    </div>

    <div v-else class="mt-8 space-y-10">
      <section v-for="group in visible" :key="group.key">
        <h2 v-if="group.items.length" class="mb-4 flex items-center gap-2 text-lg font-black tracking-tight">
          <component :is="group.icon" class="h-5 w-5 text-primary" />
          {{ group.label }}
          <span class="text-sm font-semibold text-muted-foreground">({{ group.items.length }})</span>
        </h2>
        <div class="grid gap-4 md:grid-cols-2">
          <button
            v-for="hit in group.items"
            :key="hit.id"
            type="button"
            class="flex flex-col gap-1 rounded-2xl border bg-card p-4 text-left shadow-sm transition-shadow hover:shadow-md"
            @click="open(hit)"
          >
            <span class="text-xs font-bold uppercase tracking-wide text-primary">
              {{ [hit.subtitle, hit.city].filter(Boolean).join(" · ") }}
            </span>
            <span class="text-base font-bold leading-snug">{{ hit.title }}</span>
            <span class="line-clamp-2 text-sm text-muted-foreground">{{ hit.description }}</span>
            <span v-if="hit.price" class="mt-1 text-sm font-black text-primary">{{ hit.price }}</span>
          </button>
        </div>
      </section>
    </div>
  </div>
</template>
