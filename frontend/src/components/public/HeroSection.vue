<script setup lang="ts">
import { computed } from "vue";
import { Eye, MessageSquare, Radio } from "lucide-vue-next";
import AppBadge from "@/components/ui/AppBadge.vue";
import ResponsiveImage from "@/components/ui/ResponsiveImage.vue";
import { HERO_SIZES } from "@/lib/image";
import { formatTimeAgo, getCategoryLabel } from "@/data/sample-incidents";
import type { SampleIncident } from "@/data/sample-incidents";
import pl from "@/i18n/pl";

const props = defineProps<{ incidents: SampleIncident[] }>();

const hero = computed(() => props.incidents[0]);
const secondary = computed(() => props.incidents.slice(1, 3));
</script>

<template>
  <section v-if="hero" class="container py-6">
    <div class="grid grid-cols-1 gap-4 lg:grid-cols-3">
      <RouterLink :to="`/artykuly/${hero.slug}`" class="group lg:col-span-2">
        <div class="relative aspect-[16/9] overflow-hidden rounded-xl lg:aspect-[2/1]">
          <ResponsiveImage
            :src="hero.imageUrl"
            :alt="hero.title"
            :sizes="HERO_SIZES"
            eager
            class="absolute inset-0 h-full w-full object-cover transition-transform duration-500 group-hover:scale-105"
          />
          <div class="absolute inset-0 bg-gradient-to-t from-foreground/90 via-foreground/30 to-transparent" />
          <div class="absolute inset-x-0 bottom-0 p-4 md:p-6">
            <div class="mb-2 flex items-center gap-2">
              <AppBadge v-if="hero.isBreaking" class="animate-pulse-live bg-alert text-xs font-bold text-alert-foreground">
                {{ pl.hero.breaking }}
              </AppBadge>
              <AppBadge v-if="hero.isLive" variant="outline" class="flex items-center gap-1 border-alert text-xs text-alert-foreground">
                <Radio class="h-3 w-3" /> {{ pl.hero.live }}
              </AppBadge>
              <span class="text-xs text-primary-foreground/70">{{ getCategoryLabel(hero.category).toUpperCase() }}</span>
            </div>
            <h1 class="mb-2 text-xl font-black leading-tight text-primary-foreground md:text-3xl">{{ hero.title }}</h1>
            <p class="mb-3 line-clamp-2 max-w-2xl text-sm text-primary-foreground/80">{{ hero.summary }}</p>
            <div class="flex items-center gap-4 text-xs text-primary-foreground/60">
              <span>{{ formatTimeAgo(hero.timestamp) }}</span>
              <span class="flex items-center gap-1"><Eye class="h-3 w-3" /> {{ hero.views.toLocaleString("pl-PL") }}</span>
              <span class="flex items-center gap-1"><MessageSquare class="h-3 w-3" /> {{ hero.comments }}</span>
            </div>
          </div>
        </div>
      </RouterLink>

      <div class="flex flex-col gap-4">
        <RouterLink v-for="item in secondary" :key="item.id" :to="`/artykuly/${item.slug}`" class="group flex-1">
          <div class="relative h-full min-h-[180px] overflow-hidden rounded-xl">
            <ResponsiveImage
              v-if="item.imageUrl"
              :src="item.imageUrl"
              :alt="item.title"
              :sizes="HERO_SIZES"
              class="absolute inset-0 h-full w-full object-cover transition-transform duration-500 group-hover:scale-105"
            />
            <div class="absolute inset-0 bg-gradient-to-t from-foreground/90 via-foreground/20 to-transparent" />
            <div class="absolute inset-x-0 bottom-0 p-4">
              <div class="mb-1 flex items-center gap-2">
                <AppBadge v-if="item.isBreaking" class="bg-alert text-[10px] font-bold text-alert-foreground">
                  {{ pl.hero.breaking }}
                </AppBadge>
                <AppBadge
                  v-if="item.isLive"
                  variant="outline"
                  class="flex items-center gap-1 border-alert text-[10px] text-alert-foreground"
                >
                  <Radio class="h-2.5 w-2.5" /> {{ pl.hero.live }}
                </AppBadge>
              </div>
              <h2 class="line-clamp-2 text-sm font-bold leading-tight text-primary-foreground md:text-base">
                {{ item.title }}
              </h2>
              <span class="mt-1 block text-xs text-primary-foreground/60">{{ formatTimeAgo(item.timestamp) }}</span>
            </div>
          </div>
        </RouterLink>
      </div>
    </div>
  </section>
</template>
