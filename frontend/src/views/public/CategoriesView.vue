<script setup lang="ts">
import { computed } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { ArrowLeft, MapPin } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import { fetchLocalities } from "@/api/posts.api";
import { useSeo } from "@/composables/useSeo";
import pl from "@/i18n/pl";

const FALLBACK_LOCATIONS = [
  { name: "Biłgoraj", slug: "bilgoraj" },
  { name: "Tereszpol", slug: "tereszpol" },
  { name: "Józefów", slug: "jozefow" },
  { name: "Tarnogród", slug: "tarnogrod" },
  { name: "Turobin", slug: "turobin" },
  { name: "Aleksandrów", slug: "aleksandrow" },
  { name: "Biszcza", slug: "biszcza" },
  { name: "Łukowa", slug: "lukowa" },
  { name: "Goraj", slug: "goraj" },
  { name: "Księżpol", slug: "ksiezpol" },
  { name: "Obsza", slug: "obsza" },
  { name: "Potok Górny", slug: "potok-gorny" },
  { name: "Frampol", slug: "frampol" },
];

useSeo({ title: pl.nav.category, description: "Wybierz miejscowość w powiecie biłgorajskim.", type: "website" });

const { data: localities } = useQuery({ queryKey: ["localities"], queryFn: fetchLocalities, retry: false });

const locations = computed(() =>
  localities.value && localities.value.length > 0
    ? localities.value.map((entry) => ({ name: entry.label, slug: entry.slug }))
    : FALLBACK_LOCATIONS,
);
</script>

<template>
  <div class="container mx-auto max-w-5xl flex-1 px-4 py-6">
    <RouterLink to="/" class="mb-6 inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground">
      <ArrowLeft class="h-4 w-4" />
      {{ pl.article.back }}
    </RouterLink>

    <h1 class="mb-2 text-2xl font-black md:text-4xl">{{ pl.nav.category }}</h1>
    <p class="mb-6 text-sm text-muted-foreground">
      Wybierz miejscowość — artykuły są przypisywane automatycznie na podstawie lokalizacji i treści.
    </p>

    <div v-reveal="{ preset: 'stagger-list' }" class="grid grid-cols-1 gap-4 sm:grid-cols-2 md:grid-cols-3">
      <RouterLink v-for="location in locations" :key="location.slug" :to="`/kategoria/${location.slug}`">
        <div class="group h-full cursor-pointer rounded-xl border bg-card p-6 transition-all hover:scale-[1.02] hover:bg-accent/50">
          <div class="mb-2 flex items-center gap-3">
            <div class="flex h-10 w-10 items-center justify-center rounded-lg bg-alert/10">
              <MapPin class="h-5 w-5 text-alert" />
            </div>
            <h2 class="text-lg font-bold transition-colors group-hover:text-alert">{{ location.name }}</h2>
          </div>
          <p class="text-sm text-muted-foreground">Najnowsze zdarzenia w {{ location.name }}</p>
          <AppButton variant="ghost" size="sm" class="mt-4 w-full justify-between">Przejdź</AppButton>
        </div>
      </RouterLink>
    </div>
  </div>
</template>
