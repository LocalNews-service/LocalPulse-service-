<script setup lang="ts">
import { computed, ref } from "vue";
import { useQuery } from "@tanstack/vue-query";
import AppButton from "@/components/ui/AppButton.vue";
import CategoryFilter from "@/components/public/CategoryFilter.vue";
import { fetchCategories } from "@/api/posts.api";
import { fetchEditorPosts } from "@/api/editor.api";
import { formatTimeAgo, getCategoryLabel } from "@/data/sample-incidents";
import { useAuthStore } from "@/stores/auth";

const auth = useAuthStore();
const category = ref("all");
const token = computed(() => auth.token as string);

const { data: categories } = useQuery({ queryKey: ["categories"], queryFn: fetchCategories });

const { data: posts, isLoading } = useQuery({
  queryKey: ["editor-posts", category],
  queryFn: () => fetchEditorPosts(token.value, category.value),
  enabled: computed(() => Boolean(token.value)),
});

const categoryOptions = computed(() =>
  categories.value?.length
    ? categories.value.map((entry) => ({ id: entry.id, slug: entry.slug, label: entry.label }))
    : undefined,
);
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-col gap-3 md:flex-row md:items-end md:justify-between">
      <div>
        <h1 class="text-3xl font-black">Katalog postów</h1>
        <p class="text-muted-foreground">
          Filtruj opublikowane artykuły według kategorii i dodawaj wpisy widoczne na mapie.
        </p>
      </div>
      <AppButton to="/editor/posts/new">Napisz nowy artykuł</AppButton>
    </div>

    <CategoryFilter :selected="category" :categories="categoryOptions" @select="category = $event" />

    <p v-if="isLoading">Ładowanie…</p>
    <p v-else-if="!posts?.length" class="text-muted-foreground">Brak postów w tej kategorii.</p>
    <div v-else class="space-y-3">
      <div
        v-for="post in posts"
        :key="post.id"
        class="flex flex-col justify-between gap-3 rounded-xl bg-white p-4 shadow-sm md:flex-row md:items-center"
      >
        <div>
          <p class="font-semibold">{{ post.title }}</p>
          <p class="text-xs text-muted-foreground">
            {{ getCategoryLabel(post.category) }} · {{ formatTimeAgo(new Date(post.timestamp)) }}
          </p>
        </div>
        <AppButton :to="`/artykuly/${post.slug}`" size="sm" variant="outline">Podgląd na stronie</AppButton>
      </div>
    </div>
  </div>
</template>
