<script setup lang="ts">
import { computed } from "vue";
import {
  Building2,
  Camera,
  Cloud,
  Flower2,
  Megaphone,
  Newspaper,
  Palette,
  Trophy,
  type LucideIcon,
} from "lucide-vue-next";
import TrendingSection from "@/components/public/TrendingSection.vue";
import type { PortalBlock } from "@/types";
import pl from "@/i18n/pl";

const props = defineProps<{ block: PortalBlock }>();

const ICONS: Record<string, LucideIcon> = {
  newspaper: Newspaper,
  trophy: Trophy,
  palette: Palette,
  megaphone: Megaphone,
  building: Building2,
  cloud: Cloud,
  flower: Flower2,
  camera: Camera,
};

const icon = computed(() => (props.block.iconKey ? ICONS[props.block.iconKey] ?? Newspaper : Newspaper));
const payload = computed(() => (props.block.payload ?? {}) as Record<string, unknown>);
const isInternal = computed(() => Boolean(props.block.href?.startsWith("/")));

const events = computed(
  () =>
    (payload.value.items as { date: string; title: string }[] | undefined) ?? [
      { date: "05.06", title: "Dni miasta — koncert na rynku" },
      { date: "12.06", title: "Bieg charytatywny" },
    ],
);

const pollOptions = computed(() => (payload.value.options as string[] | undefined) ?? ["Tak", "Nie"]);
</script>

<template>
  <RouterLink
    v-if="props.block.type === 'nav_link' && isInternal"
    :to="props.block.href as string"
    class="flex items-center gap-3 rounded-lg px-3 py-2 text-sm transition-colors hover:bg-muted"
  >
    <component :is="icon" class="h-4 w-4 shrink-0 text-primary" />
    <span class="font-medium">{{ props.block.label }}</span>
  </RouterLink>

  <a
    v-else-if="props.block.type === 'nav_link'"
    :href="props.block.href ?? '#'"
    class="flex items-center gap-3 rounded-lg px-3 py-2 text-sm transition-colors hover:bg-muted"
  >
    <component :is="icon" class="h-4 w-4 shrink-0 text-primary" />
    <span class="font-medium">{{ props.block.label }}</span>
  </a>

  <div v-else-if="props.block.type === 'widget_weather'" class="rounded-xl border bg-card p-4">
    <h3 class="mb-3 text-sm font-bold">{{ props.block.title ?? pl.portal.weather }}</h3>
    <p class="text-3xl font-black text-primary">{{ (payload.temp as string) ?? "—" }}</p>
    <p class="text-sm text-muted-foreground">{{ (payload.condition as string) ?? props.block.label }}</p>
  </div>

  <TrendingSection v-else-if="props.block.type === 'widget_most_read'" />

  <div v-else-if="props.block.type === 'widget_events'" class="rounded-xl border bg-card p-4">
    <h3 class="mb-3 text-sm font-bold">{{ props.block.title ?? pl.portal.events }}</h3>
    <ul class="space-y-2 text-sm">
      <li v-for="(item, index) in events" :key="index" class="flex gap-2">
        <span class="shrink-0 font-bold text-primary">{{ item.date }}</span>
        <span>{{ item.title }}</span>
      </li>
    </ul>
  </div>

  <div v-else-if="props.block.type === 'widget_poll'" class="rounded-xl border bg-card p-4">
    <h3 class="mb-3 text-sm font-bold">{{ props.block.title ?? pl.portal.poll }}</h3>
    <p class="mb-3 text-sm">{{ (payload.question as string) ?? props.block.label }}</p>
    <div class="space-y-2">
      <label v-for="option in pollOptions" :key="option"
        class="flex cursor-pointer items-center gap-2 text-sm"
      >
        <input type="radio" :name="`poll-${props.block.id}`" class="accent-primary" />
        {{ option }}
      </label>
    </div>
  </div>

  <div
    v-else-if="props.block.type === 'ad_banner'"
    class="flex min-h-[120px] items-center justify-center rounded-xl border border-dashed bg-muted/40 p-6 text-center text-xs text-muted-foreground"
  >
    {{ props.block.label }}
  </div>

  <a
    v-else-if="props.block.type === 'magazine_cover'"
    :href="props.block.href ?? '#'"
    class="block overflow-hidden rounded-xl border bg-card transition-shadow hover:shadow-md"
  >
    <img
      v-if="payload.imageUrl"
      :src="payload.imageUrl as string"
      :alt="props.block.label"
      class="h-48 w-full object-cover"
    />
    <div
      v-else
      class="flex h-48 items-center justify-center bg-accent text-sm font-semibold text-accent-foreground"
    >
      {{ props.block.label }}
    </div>
    <p v-if="props.block.title" class="p-3 text-center text-sm font-semibold">{{ props.block.title }}</p>
  </a>
</template>
