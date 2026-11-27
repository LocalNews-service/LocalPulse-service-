<script setup lang="ts">
import { computed } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { CalendarDays, MapPin } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import { fetchTrending } from "@/api/posts.api";
import { HIGHLIGHTS_PAGE } from "@/data/footer-pages";
import { formatTimeAgo, getCategoryLabel } from "@/data/sample-incidents";
import { useSeo } from "@/composables/useSeo";
import PushOptIn from "@/components/public/PushOptIn.vue";

const highlightsQuery = useQuery({
  queryKey: ["highlights"],
  queryFn: fetchTrending,
  staleTime: 60_000,
  retry: false,
});

const highlights = computed(() => highlightsQuery.data.value ?? []);

useSeo({
  title: HIGHLIGHTS_PAGE.title,
  description: HIGHLIGHTS_PAGE.description,
  url: "/wydarzenia",
});
</script>

<template>
  <div class="container py-8">
    <header class="mb-8 max-w-3xl">
      <h1 class="text-3xl font-black md:text-4xl">{{ HIGHLIGHTS_PAGE.title }}</h1>
      <p class="mt-2 text-muted-foreground">{{ HIGHLIGHTS_PAGE.description }}</p>
    </header>

    <PushOptIn class="mb-6 max-w-xl" />

    <p v-if="highlightsQuery.isLoading.value" class="text-sm text-muted-foreground">Ładowanie…</p>
    <div v-else-if="!highlights.length" class="rounded-3xl border border-dashed p-10 text-center">
      <CalendarDays class="mx-auto mb-3 h-9 w-9 text-muted-foreground" />
      <h2 class="text-lg font-black">Brak nadchodzących wydarzeń</h2>
      <p class="mt-2 text-sm text-muted-foreground">Nowe wydarzenia pojawią się tutaj.</p>
      <AppButton class="mt-4" variant="outline" to="/mapa">Zobacz mapę zdarzeń</AppButton>
    </div>

    <div v-else class="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
      <article
        v-for="item in highlights"
        :key="item.id"
        class="space-y-2 overflow-hidden rounded-2xl border bg-card shadow-sm"
      >
        <RouterLink :to="`/artykuly/${item.slug}`" class="block">
          <img
            v-if="item.imageUrl"
            :src="item.imageUrl"
            :alt="item.title"
            class="h-40 w-full object-cover"
          />
          <div class="space-y-2 p-5">
            <span class="text-xs font-bold uppercase text-primary">{{ getCategoryLabel(item.category) }}</span>
            <h2 class="line-clamp-2 font-black">{{ item.title }}</h2>
            <p class="line-clamp-2 text-sm text-muted-foreground">{{ item.summary }}</p>
            <div class="flex flex-wrap gap-3 text-xs text-muted-foreground">
              <span class="inline-flex items-center gap-1">
                <MapPin class="h-3.5 w-3.5" /> {{ item.location }}
              </span>
              <span>{{ formatTimeAgo(new Date(item.timestamp)) }}</span>
            </div>
          </div>
        </RouterLink>
      </article>
    </div>
  </div>
</template>
