<script setup lang="ts">
import { useRoute } from "vue-router";
import { ArrowLeft } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import pl from "@/i18n/pl";

const route = useRoute();
</script>

<template>
  <div class="container mx-auto flex-1 px-4 py-16 text-center">
    <h1 class="mb-3 text-2xl font-black">Ta sekcja jest w trakcie migracji</h1>
    <p class="mb-6 text-sm text-muted-foreground">
      Ścieżka <code class="rounded bg-slate-200 px-1">{{ route.path }}</code> zostanie podłączona w kolejnym kroku.
    </p>
    <AppButton to="/">
      <ArrowLeft class="mr-2 h-4 w-4" />
      {{ pl.article.backToHome }}
    </AppButton>
  </div>
</template>
