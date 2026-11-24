<script setup lang="ts">
import { computed } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { ArrowLeft } from "lucide-vue-next";
import { fetchSitePage } from "@/api/site-pages.api";
import { INFO_PAGES } from "@/data/footer-pages";
import { useSeo } from "@/composables/useSeo";
import pl from "@/i18n/pl";

const props = defineProps<{ pageKey: string }>();

const remoteQuery = useQuery({
  queryKey: computed(() => ["site-page", props.pageKey]),
  queryFn: () => fetchSitePage(props.pageKey),
  retry: false,
  staleTime: 60_000,
});

const fallback = computed(() => INFO_PAGES[props.pageKey as keyof typeof INFO_PAGES]);
const page = computed(() => {
  const remote = remoteQuery.data.value;
  if (remote && remote.isPublished) return remote;
  return fallback.value;
});
const title = computed(() => page.value?.title ?? pl.article.notFound);

useSeo({ title: title.value, description: page.value?.description ?? "", type: "website" });
</script>

<template>
  <div class="container mx-auto max-w-3xl flex-1 px-4 py-8">
    <RouterLink to="/" class="mb-6 inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground">
      <ArrowLeft class="h-4 w-4" /> {{ pl.article.back }}
    </RouterLink>

    <template v-if="page">
      <h1 class="mb-2 text-2xl font-black md:text-3xl">{{ page.title }}</h1>
      <p class="mb-8 text-sm text-muted-foreground">{{ page.description }}</p>

      <div class="space-y-8">
        <section v-for="(section, index) in page.sections" :key="index">
          <h2 v-if="section.heading" class="mb-2 text-lg font-bold">{{ section.heading }}</h2>
          <p
            v-for="(paragraph, pIndex) in section.paragraphs"
            :key="pIndex"
            class="mb-3 text-sm leading-relaxed text-muted-foreground"
          >
            {{ paragraph }}
          </p>
          <ul v-if="section.list" class="list-inside list-disc space-y-1 text-sm text-muted-foreground">
            <li v-for="(item, lIndex) in section.list" :key="lIndex">{{ item }}</li>
          </ul>
        </section>
      </div>
    </template>

    <div v-else class="py-16 text-center">
      <h1 class="mb-3 text-2xl font-bold">{{ pl.article.notFound }}</h1>
      <RouterLink to="/" class="text-sm text-primary underline">{{ pl.article.backToHome }}</RouterLink>
    </div>
  </div>
</template>
