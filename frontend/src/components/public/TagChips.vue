<script setup lang="ts">
import { computed } from "vue";
import { Hash } from "lucide-vue-next";
import type { ContentTag } from "@/types";

const props = withDefaults(
  defineProps<{ tags: ContentTag[]; activeSlug?: string; showCounts?: boolean; limit?: number }>(),
  { activeSlug: undefined, showCounts: false, limit: 0 },
);

const visible = computed(() => (props.limit > 0 ? props.tags.slice(0, props.limit) : props.tags));
</script>

<template>
  <nav aria-label="Tematy artykułu" data-testid="tag-chips">
    <ul class="flex flex-wrap gap-2">
      <li v-for="tag in visible" :key="tag.slug">
        <RouterLink
          :to="`/temat/${tag.slug}`"
          class="inline-flex items-center gap-1 rounded-full border px-3 py-1 text-xs font-semibold transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          :class="
            tag.slug === activeSlug
              ? 'border-primary bg-primary text-primary-foreground'
              : 'border-input bg-card text-muted-foreground hover:border-primary hover:text-primary'
          "
          :aria-current="tag.slug === activeSlug ? 'page' : undefined"
        >
          <Hash class="h-3 w-3" aria-hidden="true" />
          {{ tag.label }}
          <span v-if="showCounts && tag.postsCount" class="text-[10px] opacity-70">{{ tag.postsCount }}</span>
        </RouterLink>
      </li>
    </ul>
  </nav>
</template>
