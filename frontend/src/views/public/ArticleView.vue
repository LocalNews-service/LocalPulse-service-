<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import { useQuery } from "@tanstack/vue-query";
import { AlertTriangle, ArrowLeft, Clock, Eye, Loader2, MapPin, MessageSquare, Radio } from "lucide-vue-next";
import AppBadge from "@/components/ui/AppBadge.vue";
import AppButton from "@/components/ui/AppButton.vue";
import ShareButtons from "@/components/public/ShareButtons.vue";
import { sampleIncidents, formatTimeAgo, getCategoryLabel, getSeverityColor, getSeverityLabel } from "@/data/sample-incidents";
import { fetchPost } from "@/api/posts.api";
import { toIncident } from "@/lib/incident";
import { useSeo } from "@/composables/useSeo";
import pl from "@/i18n/pl";

const route = useRoute();
const slug = computed(() => String(route.params.slug ?? ""));

const { data: fromApi, isLoading, isError } = useQuery({
  queryKey: ["post", slug],
  queryFn: () => fetchPost(slug.value),
  enabled: computed(() => Boolean(slug.value)),
  retry: false,
});

const sampleArticle = computed(() => sampleIncidents.find((item) => item.slug === slug.value || item.id === slug.value));

const article = computed(() => {
  if (!isError.value && fromApi.value) return toIncident(fromApi.value);
  return sampleArticle.value;
});

useSeo({
  title: article.value?.title ?? pl.article.notFound,
  description: article.value?.summary ?? pl.article.notFound,
  image: article.value?.imageUrl,
  url: `/artykuly/${slug.value}`,
});
</script>

<template>
  <div class="container mx-auto max-w-4xl px-4 py-6">
    <div v-if="isLoading" class="flex min-h-[50vh] items-center justify-center">
      <Loader2 class="h-8 w-8 animate-spin text-muted-foreground" />
    </div>

    <div v-else-if="!article" class="py-20 text-center">
      <h1 class="mb-4 text-2xl font-bold">{{ pl.article.notFound }}</h1>
      <AppButton to="/">{{ pl.article.backToHome }}</AppButton>
    </div>

    <template v-else>
      <RouterLink to="/" class="mb-4 inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground">
        <ArrowLeft class="h-4 w-4" /> {{ pl.article.back }}
      </RouterLink>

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
        <span class="text-sm text-muted-foreground">{{ getCategoryLabel(article.category) }}</span>
      </div>

      <h1 class="mb-4 text-2xl font-black leading-tight md:text-4xl">{{ article.title }}</h1>

      <div class="mb-6 flex flex-wrap items-center gap-4 text-sm text-muted-foreground">
        <span class="flex items-center gap-1"><Clock class="h-4 w-4" /> {{ formatTimeAgo(article.timestamp) }}</span>
        <span class="flex items-center gap-1"><MapPin class="h-4 w-4" /> {{ article.location }}</span>
        <span class="flex items-center gap-1">
          <Eye class="h-4 w-4" /> {{ article.views.toLocaleString("pl-PL") }}
        </span>
        <span class="flex items-center gap-1"><MessageSquare class="h-4 w-4" /> {{ article.comments }}</span>
      </div>

      <div v-if="article.imageUrl" class="mb-6 aspect-video overflow-hidden rounded-xl">
        <img :src="article.imageUrl" :alt="article.title" class="h-full w-full object-cover" loading="eager" />
      </div>

      <div class="mb-6 rounded-xl border bg-accent/50 p-4">
        <h3 class="mb-2 flex items-center gap-1 text-sm font-bold">
          <AlertTriangle class="h-4 w-4 text-alert" /> {{ pl.article.quickFacts }}
        </h3>
        <ul class="list-inside list-disc space-y-1 text-sm text-muted-foreground">
          <li>{{ article.summary }}</li>
          <li>{{ pl.article.location }}: {{ article.location }}</li>
          <li>{{ pl.article.severity }}: {{ getSeverityLabel(article.severity) }}</li>
        </ul>
      </div>

      <div class="mb-8 max-w-none">
        <p class="whitespace-pre-wrap text-base leading-relaxed">{{ article.content }}</p>
      </div>

      <template v-if="article.timeline && article.timeline.length > 0">
        <hr class="my-6 border-border" />
        <h3 class="mb-4 text-lg font-bold">{{ pl.article.timeline }}</h3>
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

      <div class="flex flex-wrap gap-3">
        <ShareButtons :url="`/artykuly/${article.slug}`" :title="article.title" :description="article.summary" />
        <AppButton to="/user/new" size="sm" class="gap-1 bg-alert text-alert-foreground hover:bg-alert/90">
          <AlertTriangle class="h-4 w-4" /> {{ pl.article.reportSimilar }}
        </AppButton>
      </div>
    </template>
  </div>
</template>
