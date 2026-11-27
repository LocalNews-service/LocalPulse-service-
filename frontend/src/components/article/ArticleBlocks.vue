<script setup lang="ts">
import { ref } from "vue";
import { ChevronLeft, ChevronRight, Quote } from "lucide-vue-next";
import type { ArticleBlock } from "@/lib/article";

const props = defineProps<{ blocks: ArticleBlock[] }>();

const galleryIndex = ref<Record<number, number>>({});

function slide(index: number): number {
  return galleryIndex.value[index] ?? 0;
}

function move(index: number, total: number, delta: number): void {
  const next = (slide(index) + delta + total) % total;
  galleryIndex.value = { ...galleryIndex.value, [index]: next };
}
</script>

<template>
  <div class="article-body">
    <template v-for="(block, index) in props.blocks" :key="index">
      <p v-if="block.type === 'paragraph'" class="mb-5 text-[1.0625rem] leading-[1.75] text-foreground/90">
        {{ block.text }}
      </p>

      <component
        :is="block.level === 3 ? 'h3' : 'h2'"
        v-else-if="block.type === 'heading'"
        :id="`sekcja-${index}`"
        class="mb-3 mt-8 scroll-mt-24 font-black tracking-tight"
        :class="block.level === 3 ? 'text-lg' : 'text-2xl'"
      >
        {{ block.text }}
      </component>

      <figure v-else-if="block.type === 'image'" class="mb-6">
        <img
          :src="block.src"
          :alt="block.alt"
          class="w-full rounded-xl object-cover"
          loading="lazy"
          decoding="async"
        />
        <figcaption v-if="block.caption" class="mt-2 text-xs text-muted-foreground">{{ block.caption }}</figcaption>
      </figure>

      <figure v-else-if="block.type === 'gallery'" class="mb-6">
        <div class="relative overflow-hidden rounded-xl bg-muted">
          <img
            :src="block.images[slide(index)]?.src"
            :alt="block.images[slide(index)]?.alt"
            class="aspect-video w-full object-cover"
            loading="lazy"
            decoding="async"
          />
          <button
            type="button"
            class="absolute left-2 top-1/2 -translate-y-1/2 rounded-full bg-background/85 p-2 shadow"
            aria-label="Poprzednie zdjęcie"
            @click="move(index, block.images.length, -1)"
          >
            <ChevronLeft class="h-4 w-4" />
          </button>
          <button
            type="button"
            class="absolute right-2 top-1/2 -translate-y-1/2 rounded-full bg-background/85 p-2 shadow"
            aria-label="Następne zdjęcie"
            @click="move(index, block.images.length, 1)"
          >
            <ChevronRight class="h-4 w-4" />
          </button>
          <span class="absolute bottom-2 right-2 rounded bg-black/60 px-2 py-0.5 text-xs font-semibold text-white">
            {{ slide(index) + 1 }} / {{ block.images.length }}
          </span>
        </div>
        <figcaption v-if="block.images[slide(index)]?.caption" class="mt-2 text-xs text-muted-foreground">
          {{ block.images[slide(index)]?.caption }}
        </figcaption>
      </figure>

      <blockquote v-else-if="block.type === 'quote'" class="mb-6 border-l-4 border-primary pl-4">
        <Quote class="mb-1 h-5 w-5 text-primary" />
        <p class="text-lg font-semibold leading-snug">{{ block.text }}</p>
        <footer v-if="block.author" class="mt-2 text-sm text-muted-foreground">— {{ block.author }}</footer>
      </blockquote>

      <figure v-else-if="block.type === 'video'" class="mb-6">
        <video
          v-if="block.src"
          :src="block.src"
          :poster="block.poster"
          class="w-full rounded-xl"
          controls
          preload="metadata"
          :aria-label="block.title"
        />
        <figcaption class="mt-2 text-xs text-muted-foreground">{{ block.title }}</figcaption>
      </figure>

      <aside v-else-if="block.type === 'box'" class="mb-6 rounded-xl border-l-4 border-primary bg-primary/5 p-4">
        <h3 class="mb-1 text-sm font-black uppercase tracking-wide text-primary">{{ block.title }}</h3>
        <p class="text-sm leading-relaxed text-foreground/90">{{ block.text }}</p>
      </aside>
    </template>
  </div>
</template>
