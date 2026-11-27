<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { fetchCategories } from "@/api/posts.api";

const { data: categories } = useQuery({ queryKey: ["categories"], queryFn: fetchCategories, retry: false });

const fallback = ["Wiadomości", "Biznes", "Sport", "Kultura", "Technologie", "Zdrowie", "Motoryzacja", "Nieruchomości"];

const items = () => {
  const list = categories.value ?? [];
  if (list.length === 0) return fallback.map((label) => ({ label, to: "/categories" }));
  return list.map((category) => ({ label: category.label, to: `/kategoria/${category.slug}` }));
};
</script>

<template>
  <nav class="border-b bg-card" aria-label="Sekcje serwisu">
    <div class="container flex gap-1 overflow-x-auto py-1.5">
      <RouterLink
        v-for="item in items()"
        :key="item.label"
        :to="item.to"
        class="shrink-0 rounded-lg px-3 py-1.5 text-sm font-semibold text-foreground/75 transition-colors hover:bg-primary/5 hover:text-primary"
      >
        {{ item.label }}
      </RouterLink>
    </div>
  </nav>
</template>
