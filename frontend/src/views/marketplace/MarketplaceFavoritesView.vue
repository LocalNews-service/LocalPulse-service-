<script setup lang="ts">
import { Heart } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import MarketplaceAdCard from "@/components/marketplace/MarketplaceAdCard.vue";
import { useAdsFavorites } from "@/composables/useAdsFavorites";
import { useSeo } from "@/composables/useSeo";
import { useAuthStore } from "@/stores/auth";

const auth = useAuthStore();
const favorites = useAdsFavorites();

useSeo({
  title: "Obserwowane ogłoszenia",
  description: "Twoje obserwowane oferty z ogłoszeń lokalnych.",
  url: "/favorites",
});
</script>

<template>
  <div class="container py-8">
    <div class="mb-6">
      <h1 class="text-3xl font-black md:text-4xl">Obserwowane ogłoszenia</h1>
      <p class="mt-2 text-muted-foreground">
        Oferty, które zapisałeś: {{ favorites.favoriteIds.value.size }}.
      </p>
    </div>

    <p v-if="favorites.isLoading.value" class="text-muted-foreground">Ładowanie…</p>

    <div v-else-if="!favorites.favorites.value?.length" class="rounded-3xl border border-dashed p-12 text-center">
      <Heart class="mx-auto mb-3 h-10 w-10 text-muted-foreground" />
      <h2 class="text-xl font-black">Brak obserwowanych ogłoszeń</h2>
      <p class="mt-2 text-muted-foreground">Kliknij „Obserwuj” na ogłoszeniu, aby zapisać je tutaj.</p>
      <AppButton class="mt-4" variant="outline" to="/ads">Przeglądaj ogłoszenia</AppButton>
    </div>

    <div v-else class="grid gap-5 sm:grid-cols-2 xl:grid-cols-3">
      <MarketplaceAdCard
        v-for="ad in favorites.favorites.value"
        :key="ad.id"
        :ad="ad"
        :is-favorite="true"
        :favorite-enabled="auth.isAuthenticated"
        @favorite="favorites.toggle"
      />
    </div>
  </div>
</template>
