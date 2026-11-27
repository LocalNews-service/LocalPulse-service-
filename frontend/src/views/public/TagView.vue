<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import { useQuery } from "@tanstack/vue-query";
import { ArrowLeft, Hash } from "lucide-vue-next";
import AppSkeleton from "@/components/ui/AppSkeleton.vue";
import StatePanel from "@/components/ui/StatePanel.vue";
import IncidentCard from "@/components/public/IncidentCard.vue";
import TagChips from "@/components/public/TagChips.vue";
import { fetchTag, fetchTags } from "@/api/community.api";
import { toIncident } from "@/lib/incident";
import { useSeo } from "@/composables/useSeo";

const route = useRoute();
const slug = computed(() => String(route.params.slug ?? ""));

const tagQuery = useQuery({
  queryKey: computed(() => ["tag", slug.value]),
  queryFn: () => fetchTag(slug.value),
  enabled: computed(() => Boolean(slug.value)),
  retry: false,
  staleTime: 60_000,
});

const topicsQuery = useQuery({
  queryKey: ["tags", "cloud"],
  queryFn: () => fetchTags(24),
  staleTime: 300_000,
});

const tag = computed(() => tagQuery.data.value?.tag ?? null);
const posts = computed(() => (tagQuery.data.value?.posts ?? []).map(toIncident));
const topics = computed(() => topicsQuery.data.value ?? []);

useSeo({
  title: computed(() => (tag.value ? `${tag.value.label} — tematy` : "Temat")),
  description: computed(() =>
    tag.value
      ? `Wszystkie materiały o temacie ${tag.value.label} w Panoramie Kraju.`
      : "Tematy w Panoramie Kraju.",
  ),
  url: computed(() => `/temat/${slug.value}`),
  jsonLd: computed(() =>
    tag.value
      ? {
          "@type": "CollectionPage",
          name: tag.value.label,
          description: tag.value.description || undefined,
          url: `/temat/${tag.value.slug}`,
          mainEntity: {
            "@type": "ItemList",
            numberOfItems: posts.value.length,
            itemListElement: posts.value.slice(0, 10).map((post, index) => ({
              "@type": "ListItem",
              position: index + 1,
              url: `/artykuly/${post.slug}`,
              name: post.title,
            })),
          },
        }
      : { "@type": "WebPage", name: "Temat" },
  ),
});
</script>

<template>
  <div class="container mx-auto max-w-6xl px-4 py-6">
    <RouterLink
      to="/"
      class="mb-4 inline-flex items-center gap-1 text-sm font-semibold text-muted-foreground hover:text-primary"
    >
      <ArrowLeft class="h-4 w-4" aria-hidden="true" /> Strona główna
    </RouterLink>

    <div v-if="tagQuery.isLoading.value" class="space-y-4">
      <AppSkeleton :lines="2" />
      <AppSkeleton :lines="6" />
    </div>

    <StatePanel
      v-else-if="!tag"
      variant="error"
      title="Nie znaleźliśmy tego tematu"
      description="Temat mógł zostać zmieniony lub usunięty."
      action-label="Wróć na stronę główną"
      to="/"
    />

    <template v-else>
      <header class="mb-8">
        <span class="inline-flex items-center gap-1 rounded-full bg-primary/10 px-3 py-1 text-xs font-bold uppercase tracking-wide text-primary">
          <Hash class="h-3 w-3" aria-hidden="true" /> Temat
        </span>
        <h1 class="mt-3 text-2xl font-black tracking-tight md:text-4xl">{{ tag.label }}</h1>
        <p v-if="tag.description" class="mt-2 max-w-3xl text-base text-muted-foreground">{{ tag.description }}</p>
        <p class="mt-1 text-sm font-semibold text-muted-foreground">{{ posts.length }} materiałów</p>
      </header>

      <div class="grid gap-8 lg:grid-cols-[minmax(0,1fr)_300px]">
        <section aria-labelledby="tag-posts">
          <h2 id="tag-posts" class="sr-only">Materiały w temacie</h2>
          <p v-if="!posts.length" class="rounded-2xl border border-dashed p-8 text-center text-sm text-muted-foreground">
            W tym temacie nie ma jeszcze materiałów.
          </p>
          <ul v-else class="space-y-3">
            <li v-for="post in posts" :key="post.id">
              <IncidentCard :incident="post" />
            </li>
          </ul>
        </section>

        <aside class="space-y-6">
          <section v-if="topics.length" class="rounded-2xl border bg-card p-5">
            <h2 class="mb-3 text-sm font-black uppercase tracking-wide text-muted-foreground">Inne tematy</h2>
            <TagChips :tags="topics" :active-slug="slug" :limit="24" show-counts />
          </section>
        </aside>
      </div>
    </template>
  </div>
</template>
