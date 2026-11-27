<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import { useQuery } from "@tanstack/vue-query";
import { ArrowLeft, FileText } from "lucide-vue-next";
import AppSkeleton from "@/components/ui/AppSkeleton.vue";
import StatePanel from "@/components/ui/StatePanel.vue";
import AuthorCard from "@/components/public/AuthorCard.vue";
import IncidentCard from "@/components/public/IncidentCard.vue";
import TagChips from "@/components/public/TagChips.vue";
import { fetchAuthor, fetchTags } from "@/api/community.api";
import { toIncident } from "@/lib/incident";
import { useSeo } from "@/composables/useSeo";

const route = useRoute();
const slug = computed(() => String(route.params.slug ?? ""));

const authorQuery = useQuery({
  queryKey: computed(() => ["author", slug.value]),
  queryFn: () => fetchAuthor(slug.value),
  enabled: computed(() => Boolean(slug.value)),
  retry: false,
  staleTime: 60_000,
});

const topicsQuery = useQuery({
  queryKey: ["tags", "cloud"],
  queryFn: () => fetchTags(12),
  staleTime: 300_000,
});

const author = computed(() => authorQuery.data.value?.author ?? null);
const posts = computed(() => (authorQuery.data.value?.posts ?? []).map(toIncident));
const topics = computed(() => topicsQuery.data.value ?? []);

useSeo({
  title: computed(() => (author.value ? `${author.value.name} — autorzy` : "Autor")),
  description: computed(() =>
    author.value
      ? `${author.value.name}: ${author.value.bio || "teksty w Panoramie Kraju"}`.slice(0, 300)
      : "Autorzy Panoramy Kraju.",
  ),
  url: computed(() => `/autor/${slug.value}`),
  jsonLd: computed(() =>
    author.value
      ? {
          "@type": "Person",
          name: author.value.name,
          description: author.value.bio || undefined,
          url: `/autor/${author.value.slug}`,
          worksFor: { "@type": "Organization", name: "Panorama Kraju" },
        }
      : { "@type": "WebPage", name: "Autor" },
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

    <div v-if="authorQuery.isLoading.value" class="space-y-4">
      <AppSkeleton :lines="3" />
      <AppSkeleton :lines="6" />
    </div>

    <StatePanel
      v-else-if="!author"
      variant="error"
      title="Nie znaleźliśmy tego autora"
      description="Profil mógł zostać zmieniony lub usunięty."
      action-label="Wróć na stronę główną"
      to="/"
    />

    <template v-else>
      <header class="mb-8">
        <h1 class="text-2xl font-black tracking-tight md:text-4xl">{{ author.name }}</h1>
        <p class="mt-2 max-w-3xl text-base text-muted-foreground">
          {{ author.bio || "Autor publikuje w Panoramie Kraju." }}
        </p>
      </header>

      <div class="grid gap-8 lg:grid-cols-[minmax(0,1fr)_300px]">
        <section aria-labelledby="author-posts">
          <h2 id="author-posts" class="mb-4 flex items-center gap-2 text-lg font-black">
            <FileText class="h-4 w-4" aria-hidden="true" />
            Teksty autora ({{ posts.length }})
          </h2>

          <p v-if="!posts.length" class="rounded-2xl border border-dashed p-8 text-center text-sm text-muted-foreground">
            Ten autor nie ma jeszcze opublikowanych tekstów.
          </p>
          <ul v-else class="space-y-3">
            <li v-for="post in posts" :key="post.id">
              <IncidentCard :incident="post" />
            </li>
          </ul>
        </section>

        <aside class="space-y-6">
          <AuthorCard :author="author" compact />
          <section v-if="topics.length" class="rounded-2xl border bg-card p-5">
            <h2 class="mb-3 text-sm font-black uppercase tracking-wide text-muted-foreground">Tematy</h2>
            <TagChips :tags="topics" :limit="12" show-counts />
          </section>
        </aside>
      </div>
    </template>
  </div>
</template>
