<script setup lang="ts">
import { computed, ref } from "vue";
import { useQuery } from "@tanstack/vue-query";
import HeroSection from "@/components/public/HeroSection.vue";
import IncidentCard from "@/components/public/IncidentCard.vue";
import CategoryFilter from "@/components/public/CategoryFilter.vue";
import { sampleIncidents } from "@/data/sample-incidents";
import { fetchPosts, fetchCategories } from "@/api/posts.api";
import { toIncident } from "@/lib/incident";
import { useSeo } from "@/composables/useSeo";
import pl from "@/i18n/pl";

const selectedCategory = ref("all");

useSeo({ title: pl.nav.home, description: pl.index.metaDescription, type: "website" });

const { data: categories } = useQuery({
  queryKey: ["categories"],
  queryFn: fetchCategories,
  retry: false,
});

const { data: posts, isError } = useQuery({
  queryKey: ["posts", selectedCategory],
  queryFn: () => fetchPosts({ category: selectedCategory.value }),
  retry: false,
});

const list = computed(() => {
  if (!isError.value && posts.value && posts.value.length > 0) {
    return posts.value.map(toIncident);
  }
  return sampleIncidents;
});

const filtered = computed(() =>
  selectedCategory.value === "all"
    ? list.value
    : list.value.filter(
        (incident) =>
          incident.category === selectedCategory.value ||
          (incident as { categorySlug?: string }).categorySlug === selectedCategory.value,
      ),
);

const categoryOptions = computed(() =>
  categories.value && categories.value.length > 0
    ? categories.value.map((entry) => ({ id: entry.id, slug: entry.slug, label: entry.label }))
    : undefined,
);
</script>

<template>
  <div>
    <HeroSection :incidents="filtered" />

    <div class="container pb-12">
      <div class="mx-auto max-w-4xl space-y-4">
        <div class="flex items-center justify-between">
          <h2 class="text-lg font-bold">{{ pl.index.latestIncidents }}</h2>
        </div>
        <CategoryFilter :selected="selectedCategory" :categories="categoryOptions" @select="selectedCategory = $event" />
        <div v-reveal class="space-y-3">
          <IncidentCard v-for="incident in filtered" :key="incident.id" :incident="incident" />
        </div>
      </div>
    </div>
  </div>
</template>
