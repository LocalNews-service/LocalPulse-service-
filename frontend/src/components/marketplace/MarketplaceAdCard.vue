<script setup lang="ts">
import { computed } from "vue";
import { Clock, Eye, Heart, Lock, MapPin, Navigation, Star } from "lucide-vue-next";
import AppBadge from "@/components/ui/AppBadge.vue";
import { adTypeLabel, formatAdPrice } from "@/lib/ads";
import { cn } from "@/lib/utils";
import type { MarketplaceAd } from "@/types";

const props = withDefaults(
  defineProps<{
    ad: MarketplaceAd;
    isFavorite?: boolean;
    favoriteEnabled?: boolean;
  }>(),
  { isFavorite: false, favoriteEnabled: true },
);

const emit = defineEmits<{ favorite: [id: string] }>();

const image = computed(() => props.ad.images?.[0]?.url ?? null);
const createdLabel = computed(() =>
  new Date(props.ad.createdAt).toLocaleDateString("pl-PL", { day: "numeric", month: "short" }),
);
const priceLabel = computed(() => formatAdPrice(props.ad.price));

function onFavorite(): void {
  emit("favorite", props.ad.id);
}
</script>

<template>
  <article
    :class="
      cn(
        'group relative flex h-full flex-col overflow-hidden rounded-3xl border bg-card shadow-sm transition hover:-translate-y-1 hover:shadow-xl',
        props.ad.isPromoted && 'border-amber-400 bg-gradient-to-b from-amber-50/70 to-card ring-2 ring-amber-200/70',
      )
    "
  >
    <div
      v-if="props.ad.isPromoted"
      class="flex items-center justify-between bg-gradient-to-r from-amber-500 to-orange-500 px-3 py-1 text-[10px] font-black uppercase tracking-wide text-white"
    >
      <span class="inline-flex items-center gap-1"><Star class="h-3 w-3 fill-white" /> Oferta wyróżniona</span>
      <span>Priorytet</span>
    </div>

    <RouterLink :to="`/ads/${props.ad.id}`" class="relative block h-52 overflow-hidden bg-muted">
      <img
        v-if="image"
        :src="image"
        :alt="props.ad.title"
        class="h-full w-full object-cover transition duration-500 group-hover:scale-105"
      />
      <div v-else class="flex h-full w-full items-center justify-center text-muted-foreground">
        <MapPin class="h-10 w-10 opacity-40" />
      </div>
      <AppBadge class="absolute left-3 top-3 shadow">{{ adTypeLabel(props.ad.type) }}</AppBadge>
      <div class="absolute bottom-3 left-3 rounded-xl bg-background/95 px-3 py-1 text-lg font-black shadow">
        {{ priceLabel }}
      </div>
      <div
        v-if="typeof props.ad.distanceKm === 'number'"
        class="absolute bottom-3 right-3 inline-flex items-center gap-1 rounded-xl bg-slate-950/90 px-2.5 py-1 text-xs font-bold text-white"
      >
        <Navigation class="h-3 w-3" /> {{ props.ad.distanceKm }} km
      </div>
      <div
        v-if="props.ad.status === 'RESERVED'"
        class="absolute inset-0 flex items-center justify-center bg-amber-500/65 backdrop-blur-[2px]"
      >
        <span class="inline-flex items-center gap-1 rounded-full bg-amber-950 px-4 py-2 text-sm font-black uppercase text-white">
          <Lock class="h-4 w-4" /> Zarezerwowane
        </span>
      </div>
      <div
        v-if="props.ad.status === 'SOLD'"
        class="absolute inset-0 flex items-center justify-center bg-black/60 backdrop-blur-[2px]"
      >
        <span class="-rotate-6 rounded-full bg-red-600 px-4 py-2 text-sm font-black uppercase text-white">Sprzedane</span>
      </div>
    </RouterLink>

    <div class="flex flex-1 flex-col gap-3 p-4">
      <div class="flex items-center justify-between gap-2 text-xs text-muted-foreground">
        <span class="truncate rounded-lg bg-muted px-2.5 py-1 font-bold text-foreground">
          {{ props.ad.category?.name ?? "Inne" }}
        </span>
        <span class="inline-flex items-center gap-1"><Eye class="h-3.5 w-3.5" /> {{ props.ad.views }}</span>
      </div>

      <RouterLink :to="`/ads/${props.ad.id}`" class="block">
        <h3 class="line-clamp-2 text-base font-black leading-snug transition group-hover:text-primary">
          {{ props.ad.title }}
        </h3>
      </RouterLink>
      <p class="line-clamp-2 text-sm text-muted-foreground">{{ props.ad.description }}</p>

      <div class="mt-auto space-y-3 border-t pt-3">
        <div class="flex items-center justify-between gap-2 text-xs text-muted-foreground">
          <span class="inline-flex min-w-0 items-center gap-1 truncate">
            <MapPin class="h-3.5 w-3.5 shrink-0" /> {{ props.ad.city }}
          </span>
          <span class="inline-flex shrink-0 items-center gap-1">
            <Clock class="h-3.5 w-3.5" /> {{ createdLabel }}
          </span>
        </div>

        <button
          v-if="props.favoriteEnabled"
          type="button"
          :class="
            cn(
              'inline-flex h-9 w-full items-center justify-center gap-2 rounded-xl border text-sm font-medium transition',
              props.isFavorite
                ? 'border-transparent bg-red-600 text-white hover:bg-red-700'
                : 'border-input bg-background hover:bg-accent',
            )
          "
          @click.prevent="onFavorite"
        >
          <Heart :class="cn('h-4 w-4', props.isFavorite && 'fill-white')" />
          {{ props.isFavorite ? "Obserwujesz" : "Obserwuj" }}
        </button>
      </div>
    </div>
  </article>
</template>
