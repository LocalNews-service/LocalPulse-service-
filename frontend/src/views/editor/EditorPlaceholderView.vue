<script setup lang="ts">
import { useRoute } from "vue-router";

const route = useRoute();
</script>

<template>
  <div class="space-y-6">
    <h1 class="text-3xl font-black">Moduł w przygotowaniu</h1>
    <p class="text-muted-foreground">
      Ścieżka <code class="rounded bg-slate-200 px-1">{{ route.path }}</code> zostanie podłączona w kolejnym etapie.
    </p>
  </div>
</template>
