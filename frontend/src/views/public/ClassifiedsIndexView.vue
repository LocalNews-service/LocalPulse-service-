<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import { useQuery } from "@tanstack/vue-query";
import { ArrowRight, Megaphone, Sparkles } from "lucide-vue-next";
import AppBadge from "@/components/ui/AppBadge.vue";
import AppButton from "@/components/ui/AppButton.vue";
import { fetchPublicClassifieds } from "@/api/classifieds.api";
import { CLASSIFIEDS_CONTENT } from "@/data/footer-pages";
import { useSeo } from "@/composables/useSeo";

const route = useRoute();
const action = computed(() => (typeof route.params.action === "string" ? route.params.action : "index"));
const content = computed(() => CLASSIFIEDS_CONTENT[action.value] ?? CLASSIFIEDS_CONTENT.index);
const featuredOnly = computed(() => action.value === "wyroznione");

const classifiedsQuery = useQuery({
  queryKey: computed(() => ["classifieds", "public", featuredOnly.value]),
  queryFn: () => fetchPublicClassifieds(featuredOnly.value),
  staleTime: 60_000,
  retry: false,
});

const items = computed(() => classifiedsQuery.data.value ?? []);

useSeo({
  title: content.value.title,
  description: content.value.description,
  url: `/ogloszenia/${action.value === "index" ? "" : action.value}`,
});
</script>

<template>
  <div class="container py-8">
    <header class="mb-8 max-w-3xl">
      <h1 class="text-3xl font-black md:text-4xl">{{ content.title }}</h1>
      <p class="mt-2 text-muted-foreground">{{ content.description }}</p>
    </header>

    <div class="grid gap-6 lg:grid-cols-[1fr_300px]">
      <section class="space-y-4">
        <p v-if="classifiedsQuery.isLoading.value" class="text-sm text-muted-foreground">Ładowanie…</p>
        <div v-else-if="!items.length" class="rounded-3xl border border-dashed p-10 text-center">
          <Megaphone class="mx-auto mb-3 h-9 w-9 text-muted-foreground" />
          <h2 class="text-lg font-black">Brak ogłoszeń</h2>
          <p class="mt-2 text-sm text-muted-foreground">Dodaj pierwsze ogłoszenie w tej sekcji.</p>
          <AppButton class="mt-4" variant="outline" to="/user/classifieds/new">Dodaj ogłoszenie</AppButton>
        </div>
        <div v-else class="grid gap-4 sm:grid-cols-2">
          <article
            v-for="item in items"
            :key="item.id"
            class="space-y-2 rounded-2xl border bg-card p-5 shadow-sm"
          >
            <div class="flex items-center justify-between gap-2">
              <AppBadge variant="secondary">{{ item.category }}</AppBadge>
              <AppBadge v-if="item.isFeatured" class="gap-1">
                <Sparkles class="h-3 w-3" /> Wyróżnione
              </AppBadge>
            </div>
            <h2 class="font-black">{{ item.title }}</h2>
            <p class="line-clamp-3 text-sm text-muted-foreground">{{ item.description }}</p>
            <div class="flex flex-wrap gap-3 text-xs text-muted-foreground">
              <span v-if="item.price">{{ item.price }}</span>
              <span v-if="item.location">{{ item.location }}</span>
            </div>
          </article>
        </div>
      </section>

      <aside class="space-y-4">
        <div class="rounded-2xl border bg-card p-5 shadow-sm">
          <h2 class="font-black">Dodaj ogłoszenie</h2>
          <p class="mt-1 text-sm text-muted-foreground">Bezpłatnie, po moderacji redakcji.</p>
          <AppButton class="mt-3" block to="/user/classifieds/new">
            Dodaj <ArrowRight class="h-4 w-4" />
          </AppButton>
        </div>
        <div class="rounded-2xl border bg-card p-5 shadow-sm">
          <h2 class="font-black">Giełda lokalna</h2>
          <p class="mt-1 text-sm text-muted-foreground">
            Pełna giełda z mapą, filtrami i obserwowanymi ofertami.
          </p>
          <AppButton class="mt-3" block variant="outline" to="/ads">Przejdź do ogłoszeń</AppButton>
        </div>
        <div v-for="(section, index) in content.sections" :key="index" class="rounded-2xl border bg-card p-5">
          <h3 v-if="section.heading" class="mb-2 font-bold">{{ section.heading }}</h3>
          <p v-for="(paragraph, pIndex) in section.paragraphs" :key="pIndex" class="mb-2 text-sm text-muted-foreground">
            {{ paragraph }}
          </p>
          <ul v-if="section.list" class="list-inside list-disc space-y-1 text-sm text-muted-foreground">
            <li v-for="(item, lIndex) in section.list" :key="lIndex">{{ item }}</li>
          </ul>
        </div>
      </aside>
    </div>
  </div>
</template>
