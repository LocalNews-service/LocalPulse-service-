<script setup lang="ts">
import { useRoute, useRouter } from "vue-router";
import { ArrowLeft, Compass, Home } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import { useSeo } from "@/composables/useSeo";
import pl from "@/i18n/pl";

const route = useRoute();
const router = useRouter();

useSeo({
  title: "Strona nie istnieje",
  description: "Nie znaleziono podanej strony.",
  url: route.path,
});
</script>

<template>
  <div class="relative flex min-h-[80vh] items-center justify-center overflow-hidden bg-primary px-6">
    <div class="absolute inset-0 bg-gradient-to-b from-slate-900/60 via-primary/80 to-primary" />
    <div class="pointer-events-none absolute select-none text-[140px] font-black text-white/5 md:text-[280px]">
      404
    </div>

    <div class="relative z-10 mx-auto max-w-xl text-center">
      <RouterLink to="/" class="mb-10 inline-flex items-center gap-3">
        <div class="h-10 w-10 rounded-full bg-white/20 ring-2 ring-white/40" />
        <span class="text-2xl font-black tracking-tight text-white">
          {{ pl.branding.logoPrefix }}<span class="text-white/70">{{ pl.branding.logoSuffix }}</span>
        </span>
      </RouterLink>

      <h1 class="mb-4 text-4xl font-black tracking-tight text-white md:text-6xl">Strona nie istnieje</h1>
      <p class="mx-auto mb-8 max-w-lg text-base text-slate-300">
        Adres <span class="font-semibold text-white">{{ route.fullPath }}</span> nie został znaleziony.
      </p>

      <div class="flex flex-col justify-center gap-3 sm:flex-row">
        <AppButton to="/" class="rounded-xl bg-white text-primary hover:bg-white/90">
          <Home class="h-4 w-4" /> Strona główna
        </AppButton>
        <AppButton to="/ads" variant="outline" class="rounded-xl border-white/40 bg-transparent text-white hover:bg-white/10">
          <Compass class="h-4 w-4" /> Ogłoszenia
        </AppButton>
        <AppButton variant="ghost" class="rounded-xl text-white hover:bg-white/10" @click="router.back()">
          <ArrowLeft class="h-4 w-4" /> Wstecz
        </AppButton>
      </div>
    </div>
  </div>
</template>
