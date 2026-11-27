<script setup lang="ts">
import { computed } from "vue";
import { cn } from "@/lib/utils";

export interface ContentCardAction {
  label: string;
  to?: string;
  ariaLabel?: string;
}

const props = withDefaults(
  defineProps<{
    image?: string;
    imageAlt?: string;
    category?: string;
    title: string;
    meta?: string[];
    action?: ContentCardAction;
    to?: string;
    eager?: boolean;
    class?: string;
  }>(),
  { image: undefined, imageAlt: "", category: undefined, meta: () => [], action: undefined, to: undefined, eager: false, class: undefined },
);

const ratio = "aspect-video";
const cardClass = computed(() =>
  cn(
    "group flex h-full flex-col overflow-hidden rounded-xl border bg-card",
    "transition-[transform,border-color,box-shadow] duration-200 ease-out motion-reduce:transition-none",
    "hover:-translate-y-0.5 hover:border-primary/40 hover:shadow-md focus-within:-translate-y-0.5",
    props.class,
  ),
);
</script>

<template>
  <article :class="cardClass">
    <RouterLink v-if="props.to" :to="props.to" class="flex min-h-0 flex-1 flex-col">
      <div :class="cn(ratio, 'relative w-full overflow-hidden bg-muted')">
        <img
          v-if="props.image"
          :src="props.image"
          :alt="props.imageAlt || props.title"
          class="absolute inset-0 h-full w-full object-cover"
          width="640"
          height="360"
          :loading="props.eager ? 'eager' : 'lazy'"
          :fetchpriority="props.eager ? 'high' : 'auto'"
          decoding="async"
        />
      </div>
      <div class="flex min-h-0 flex-1 flex-col gap-1 p-4">
        <span v-if="props.category" class="text-xs font-bold uppercase tracking-wide text-accent-foreground">
          {{ props.category }}
        </span>
        <h3 class="line-clamp-2 text-base font-bold leading-snug group-hover:text-primary">{{ props.title }}</h3>
        <p v-if="props.meta.length" class="mt-auto flex flex-wrap gap-x-3 gap-y-1 pt-2 text-xs text-muted-foreground">
          <span v-for="item in props.meta" :key="item">{{ item }}</span>
        </p>
      </div>
    </RouterLink>

    <div v-else class="flex min-h-0 flex-1 flex-col">
      <div :class="cn(ratio, 'relative w-full overflow-hidden bg-muted')">
        <img
          v-if="props.image"
          :src="props.image"
          :alt="props.imageAlt || props.title"
          class="absolute inset-0 h-full w-full object-cover"
          width="640"
          height="360"
          :loading="props.eager ? 'eager' : 'lazy'"
          :fetchpriority="props.eager ? 'high' : 'auto'"
          decoding="async"
        />
      </div>
      <div class="flex min-h-0 flex-1 flex-col gap-1 p-4">
        <span v-if="props.category" class="text-xs font-bold uppercase tracking-wide text-accent-foreground">
          {{ props.category }}
        </span>
        <h3 class="line-clamp-2 text-base font-bold leading-snug">{{ props.title }}</h3>
        <p v-if="props.meta.length" class="mt-auto flex flex-wrap gap-x-3 gap-y-1 pt-2 text-xs text-muted-foreground">
          <span v-for="item in props.meta" :key="item">{{ item }}</span>
        </p>
      </div>
    </div>

    <div v-if="props.action" class="border-t px-4 py-3">
      <RouterLink
        v-if="props.action.to"
        :to="props.action.to"
        :aria-label="props.action.ariaLabel ?? props.action.label"
        class="text-sm font-bold text-primary underline-offset-4 hover:underline"
      >
        {{ props.action.label }}
      </RouterLink>
      <button
        v-else
        type="button"
        :aria-label="props.action.ariaLabel ?? props.action.label"
        class="text-sm font-bold text-primary underline-offset-4 hover:underline"
        @click="$emit('action')"
      >
        {{ props.action.label }}
      </button>
    </div>
  </article>
</template>
