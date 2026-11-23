<script setup lang="ts">
import { computed } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { Briefcase, HeartHandshake, MapPin, Plus, Search, ShoppingBag, type LucideIcon } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import AppBadge from "@/components/ui/AppBadge.vue";
import { fetchMyMarketplaceAds } from "@/api/marketplace.api";
import { formatMarketplacePrice, getMarketplaceTypeLabel } from "@/lib/marketplace";
import { useAuthStore } from "@/stores/auth";

interface QuickType {
  label: string;
  desc: string;
  href: string;
  icon: LucideIcon;
}

const quickTypes: QuickType[] = [
  { label: "Praca", desc: "Oferty pracy i usługi", href: "/ads/new?type=SELL&category=Praca%20i%20us%C5%82ugi", icon: Briefcase },
  { label: "Zaginione", desc: "Osoba, zwierzę lub rzecz", href: "/ads/new?type=COMMUNITY&category=Zaginione%20i%20znalezione", icon: Search },
  { label: "Kupię", desc: "Czegoś szukam", href: "/ads/new?type=BUY", icon: ShoppingBag },
  { label: "Sprzedam / wymienię", desc: "Oferta lub wymiana", href: "/ads/new?type=SELL&category=Wymiana", icon: HeartHandshake },
];

const auth = useAuthStore();
const token = computed(() => auth.token as string);

const { data: ads, isLoading } = useQuery({
  queryKey: ["my-marketplace-ads"],
  queryFn: () => fetchMyMarketplaceAds(token.value),
  enabled: computed(() => Boolean(token.value)),
});
</script>

<template>
  <div class="space-y-8">
    <div class="flex flex-col gap-4 md:flex-row md:items-end md:justify-between">
      <div>
        <h1 class="text-3xl font-black">Moje ogłoszenia lokalne</h1>
        <p class="text-muted-foreground">Dodawaj ogłoszenia o pracy, zaginięciach, kupnie, sprzedaży i wymianie.</p>
      </div>
      <div class="flex flex-col gap-2 sm:flex-row">
        <AppButton to="/favorites" variant="outline" class="rounded-2xl">Obserwowane</AppButton>
        <AppButton to="/ads/new" class="rounded-2xl"><Plus class="mr-2 h-4 w-4" /> Dodaj ogłoszenie</AppButton>
      </div>
    </div>

    <div class="grid gap-4 md:grid-cols-4">
      <div v-for="item in quickTypes" :key="item.label" class="rounded-xl bg-white p-5 shadow-sm">
        <component :is="item.icon" class="mb-3 h-6 w-6 text-primary" />
        <h2 class="font-black">{{ item.label }}</h2>
        <p class="mb-4 text-sm text-muted-foreground">{{ item.desc }}</p>
        <AppButton :to="item.href" size="sm" variant="outline" class="w-full">Dodaj</AppButton>
      </div>
    </div>

    <div class="rounded-xl bg-white p-5 shadow-sm">
      <div class="mb-4 flex items-center justify-between">
        <div>
          <h2 class="font-black">Ogłoszeniowa mapa realtime</h2>
          <p class="text-sm text-muted-foreground">
            Mapa ofert znajduje się w sekcji ogłoszeń i używa lokalizacji GPS każdej oferty.
          </p>
        </div>
        <AppButton to="/ads" variant="outline"><MapPin class="mr-2 h-4 w-4" /> Otwórz mapę ofert</AppButton>
      </div>
    </div>

    <section class="space-y-3">
      <h2 class="text-xl font-black">Twoje aktywne wpisy</h2>
      <p v-if="isLoading">Ładowanie…</p>
      <p v-else-if="!ads?.length" class="rounded-2xl border border-dashed p-6 text-muted-foreground">
        Nie masz jeszcze ogłoszeń.
      </p>
      <div
        v-for="ad in ads ?? []"
        :key="ad.id"
        class="flex flex-col gap-3 rounded-xl bg-white p-4 shadow-sm md:flex-row md:items-center md:justify-between"
      >
        <div>
          <div class="mb-1 flex gap-2">
            <AppBadge>{{ ad.status }}</AppBadge>
            <AppBadge variant="outline">{{ getMarketplaceTypeLabel(ad.type) }}</AppBadge>
          </div>
          <p class="font-semibold">{{ ad.title }}</p>
          <p class="text-sm text-muted-foreground">{{ ad.city }} · {{ formatMarketplacePrice(ad.price) }}</p>
        </div>
        <AppButton :to="`/ads/${ad.id}`" size="sm" variant="outline">Podgląd</AppButton>
      </div>
    </section>
  </div>
</template>
