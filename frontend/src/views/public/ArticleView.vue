<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import { useQuery } from "@tanstack/vue-query";
import { AlertTriangle, Clock, Eye, MapPin, MessageSquare, Radio } from "lucide-vue-next";
import AppBadge from "@/components/ui/AppBadge.vue";
import AppButton from "@/components/ui/AppButton.vue";
import AppSkeleton from "@/components/ui/AppSkeleton.vue";
import StatePanel from "@/components/ui/StatePanel.vue";
import ShareButtons from "@/components/public/ShareButtons.vue";
import AuthorCard from "@/components/public/AuthorCard.vue";
import ContentCommunity from "@/components/public/ContentCommunity.vue";
import TagChips from "@/components/public/TagChips.vue";
import ArticleBlocks from "@/components/article/ArticleBlocks.vue";
import ArticleBreadcrumbs from "@/components/article/ArticleBreadcrumbs.vue";
import { sampleIncidents, formatTimeAgo, getCategoryLabel, getSeverityColor, getSeverityLabel } from "@/data/sample-incidents";
import { fetchPost, fetchRelated } from "@/api/posts.api";
import { toIncident } from "@/lib/incident";
import { parseBlocks, readingTime } from "@/lib/article";
import { BRAND } from "@/lib/brand";
import { breadcrumbJsonLd, useSeo } from "@/composables/useSeo";
import pl from "@/i18n/pl";

const route = useRoute();
const slug = computed(() => String(route.params.slug ?? ""));

const { data: fromApi, isLoading, isError, refetch } = useQuery({
  queryKey: ["post", slug],
  queryFn: () => fetchPost(slug.value),
  enabled: computed(() => Boolean(slug.value)),
  retry: false,
});

const { data: relatedPosts } = useQuery({
  queryKey: ["related", slug],
  queryFn: () => fetchRelated(slug.value),
  enabled: computed(() => Boolean(fromApi.value)),
  retry: false,
});

const sampleArticle = computed(() => sampleIncidents.find((item) => item.slug === slug.value || item.id === slug.value));

const article = computed(() => {
  if (!isError.value && fromApi.value) return toIncident(fromApi.value);
  return sampleArticle.value;
});

const blocks = computed(() => (article.value ? parseBlocks(article.value.content, article.value.imageUrl) : []));
const minutes = computed(() => readingTime(blocks.value));
const author = computed(() => fromApi.value?.author ?? article.value?.author ?? { name: "Redakcja", initials: "RE" });
const tags = computed(() => fromApi.value?.tags ?? []);

const crumbs = computed(() => {
  const category = article.value
    ? [{ name: getCategoryLabel(article.value.category), path: `/kategoria/${article.value.category}` }]
    : [];
  return [{ name: "Strona główna", path: "/" }, ...category, { name: article.value?.title ?? "Artykuł", path: `/artykuly/${slug.value}` }];
});

const related = computed(() =>
  (relatedPosts.value ?? []).slice(0, 3).map((post) => ({ slug: post.slug, title: post.title, category: post.category })),
);

const articleJsonLd = computed(() => {
  if (!article.value) return breadcrumbJsonLd(crumbs.value);
  return {
    "@type": "NewsArticle",
    headline: article.value.title,
    description: article.value.summary,
    image: [article.value.imageUrl].filter(Boolean),
    datePublished: new Date(article.value.timestamp).toISOString(),
    dateModified: new Date(article.value.timestamp).toISOString(),
    articleSection: getCategoryLabel(article.value.category),
    inLanguage: "pl-PL",
    mainEntityOfPage: { "@type": "WebPage", "@id": `${BRAND.domain}/artykuly/${slug.value}` },
    author: { "@type": "Person", name: author.value.name },
    publisher: { "@type": "Organization", name: BRAND.name, url: BRAND.domain },
    hasPart: breadcrumbJsonLd(crumbs.value),
  };
});

const seoTitle = computed(() => (isLoading.value ? "Artykuł" : (article.value?.title ?? pl.article.notFound)));
const seoDescription = computed(() => article.value?.summary ?? "Materiał redakcyjny Panoramy Kraju.");

useSeo({
  title: seoTitle,
  description: seoDescription,
  image: computed(() => article.value?.imageUrl),
  url: computed(() => `/artykuly/${slug.value}`),
  type: "article",
  jsonLd: articleJsonLd,
});
</script>

<template>
  <div class="container mx-auto max-w-6xl px-4 py-6">
    <div v-if="isLoading" class="grid gap-10 lg:grid-cols-[minmax(0,1fr)_300px]">
      <AppSkeleton :lines="6" />
      <AppSkeleton :lines="4" class="hidden lg:block" />
    </div>

    <StatePanel
      v-else-if="isError && !article"
      variant="error"
      title="Nie udało się pobrać artykułu"
      description="Sprawdź połączenie i spróbuj ponownie."
      action-label="Spróbuj ponownie"
      @action="refetch()"
    />

    <StatePanel
      v-else-if="!article"
      title="Nie znaleźliśmy tego artykułu"
      description="Materiał mógł zostać przeniesiony lub usunięty."
      action-label="Wróć na stronę główną"
      to="/"
    />

    <template v-else>
      <ArticleBreadcrumbs :items="crumbs" />

      <div class="grid gap-10 lg:grid-cols-[minmax(0,1fr)_300px]">
        <article>
          <div class="mb-3 flex flex-wrap items-center gap-2">
            <AppBadge v-if="article.isBreaking" class="bg-alert font-bold text-alert-foreground">
              {{ pl.hero.breaking }}
            </AppBadge>
            <AppBadge v-if="article.isLive" variant="outline" class="flex items-center gap-1 border-alert text-alert">
              <Radio class="h-3 w-3 animate-pulse-live" /> {{ pl.hero.live }}
            </AppBadge>
            <AppBadge variant="outline" :class="getSeverityColor(article.severity)">
              {{ getSeverityLabel(article.severity).toUpperCase() }}
            </AppBadge>
            <RouterLink
              :to="`/kategoria/${article.category}`"
              class="rounded text-sm font-semibold text-primary hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            >
              {{ getCategoryLabel(article.category) }}
            </RouterLink>
          </div>

          <h1 class="mb-4 text-2xl font-black leading-tight tracking-tight md:text-4xl">{{ article.title }}</h1>
          <p v-if="article.summary" class="mb-6 text-lg leading-relaxed text-muted-foreground">{{ article.summary }}</p>

          <div class="mb-6 flex flex-wrap items-center gap-x-4 gap-y-2 border-y py-3 text-sm text-muted-foreground">
            <span class="flex items-center gap-2 font-semibold text-foreground">
              <span class="grid h-8 w-8 place-items-center rounded-full bg-primary text-xs font-black text-primary-foreground">
                {{ author.initials }}
              </span>
              {{ author.name }}
            </span>
            <span class="flex items-center gap-1"><Clock class="h-4 w-4" /> {{ minutes }} min czytania</span>
            <time :datetime="new Date(article.timestamp).toISOString()">{{ formatTimeAgo(article.timestamp) }}</time>
            <span class="flex items-center gap-1"><MapPin class="h-4 w-4" /> {{ article.location }}</span>
            <span class="flex items-center gap-1"><Eye class="h-4 w-4" /> {{ article.views.toLocaleString("pl-PL") }}</span>
            <span class="flex items-center gap-1"><MessageSquare class="h-4 w-4" /> {{ article.comments }}</span>
          </div>

          <ArticleBlocks :blocks="blocks" />

          <TagChips v-if="tags.length" :tags="tags" class="my-6" />

          <template v-if="article.timeline && article.timeline.length > 0">
            <hr class="my-6 border-border" />
            <h2 class="mb-4 text-lg font-bold">{{ pl.article.timeline }}</h2>
            <div class="mb-8 space-y-4">
              <div v-for="(event, index) in article.timeline" :key="index" class="relative flex gap-4">
                <div class="flex flex-col items-center">
                  <div class="mt-1 h-3 w-3 shrink-0 rounded-full bg-alert" />
                  <div v-if="index < article.timeline.length - 1" class="mt-1 w-0.5 flex-1 bg-border" />
                </div>
                <div class="pb-4">
                  <span class="font-mono text-xs text-muted-foreground">{{ event.time }}</span>
                  <p class="text-sm">{{ event.description }}</p>
                </div>
              </div>
            </div>
          </template>

          <div class="flex flex-wrap items-center gap-3 border-t pt-4">
            <span class="text-sm font-semibold">Udostępnij:</span>
            <ShareButtons :url="`/artykuly/${article.slug}`" :title="article.title" :description="article.summary" />
            <AppButton to="/user/new" size="sm" class="gap-1 bg-alert text-alert-foreground hover:bg-alert/90">
              <AlertTriangle class="h-4 w-4" /> {{ pl.article.reportSimilar }}
            </AppButton>
          </div>

          <AuthorCard :author="author" class="mt-6" />

          <ContentCommunity
            v-if="fromApi"
            target="post"
            :slug="slug"
            :login-redirect="`/artykuly/${slug}`"
            class="mt-6"
          />
        </article>

        <aside class="space-y-6">
          <section v-if="related.length" class="rounded-2xl border bg-card p-5">
            <h2 class="mb-3 text-base font-black tracking-tight">Czytaj dalej</h2>
            <ul class="space-y-3">
              <li v-for="item in related" :key="item.slug" class="border-b pb-3 last:border-0 last:pb-0">
                <RouterLink
                  :to="`/artykuly/${item.slug}`"
                  class="group block rounded focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                >
                  <span class="block text-xs font-bold uppercase tracking-wide text-primary">{{ item.category }}</span>
                  <span class="mt-1 line-clamp-2 block text-sm font-semibold leading-snug group-hover:text-primary">
                    {{ item.title }}
                  </span>
                </RouterLink>
              </li>
            </ul>
          </section>

          <section class="brand-banner rounded-2xl p-5">
            <h2 class="brand-banner-title text-base font-black tracking-tight">Masz temat?</h2>
            <p class="brand-banner-text mt-1 text-sm">Wyślij zgłoszenie — redakcja sprawdza każde.</p>
            <AppButton to="/user/new" class="mt-3 w-full rounded-xl bg-white text-primary hover:bg-white/90">
              Zgłoś materiał
            </AppButton>
          </section>
        </aside>
      </div>
    </template>
  </div>
</template>
