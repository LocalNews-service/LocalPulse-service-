<script setup lang="ts">
import { computed } from "vue";
import { BadgeCheck, FileText, UserRound } from "lucide-vue-next";
import type { PostAuthor } from "@/types";

const props = defineProps<{ author: PostAuthor; compact?: boolean }>();

const initials = computed(() => props.author.initials || props.author.name.slice(0, 2).toUpperCase());
const profilePath = computed(() => (props.author.slug ? `/autor/${props.author.slug}` : null));
const postsCount = computed(() => props.author.postsCount ?? 0);
</script>

<template>
  <section
    class="rounded-3xl border bg-card p-5 shadow-sm"
    :class="compact ? 'sm:p-4' : 'sm:p-6'"
    data-testid="author-card"
  >
    <div class="flex flex-wrap items-start gap-4">
      <img
        v-if="author.avatarUrl"
        :src="author.avatarUrl"
        :alt="author.name"
        class="h-14 w-14 shrink-0 rounded-full object-cover"
        loading="lazy"
        decoding="async"
      />
      <div
        v-else
        class="flex h-14 w-14 shrink-0 items-center justify-center rounded-full bg-primary/10 text-lg font-black text-primary"
        aria-hidden="true"
      >
        {{ initials }}
      </div>

      <div class="min-w-0 flex-1">
        <div class="flex flex-wrap items-center gap-2">
          <component
            :is="profilePath ? 'RouterLink' : 'span'"
            :to="profilePath ?? undefined"
            class="text-base font-black hover:text-primary"
          >
            {{ author.name }}
          </component>
          <span
            v-if="author.role"
            class="inline-flex items-center gap-1 rounded-full bg-muted px-2 py-0.5 text-[11px] font-semibold text-muted-foreground"
          >
            <BadgeCheck class="h-3 w-3" aria-hidden="true" />
            {{ author.role }}
          </span>
        </div>

        <p v-if="author.bio" class="mt-1 line-clamp-3 text-sm text-muted-foreground">
          {{ author.bio }}
        </p>
        <p v-else class="mt-1 text-sm text-muted-foreground">
          Autor w Panoramie Kraju.
        </p>

        <div class="mt-3 flex flex-wrap items-center gap-3 text-xs font-semibold text-muted-foreground">
          <span class="inline-flex items-center gap-1">
            <FileText class="h-3.5 w-3.5" aria-hidden="true" />
            {{ postsCount }} {{ postsCount === 1 ? "artykuł" : "artykułów" }}
          </span>
          <RouterLink
            v-if="profilePath"
            :to="profilePath"
            class="inline-flex items-center gap-1 text-primary hover:underline"
          >
            <UserRound class="h-3.5 w-3.5" aria-hidden="true" />
            Wszystkie teksty autora
          </RouterLink>
        </div>
      </div>
    </div>
  </section>
</template>
