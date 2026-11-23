<script setup lang="ts">
import { computed } from "vue";
import { useQuery } from "@tanstack/vue-query";
import AppButton from "@/components/ui/AppButton.vue";
import StatusBadge from "@/components/cms/StatusBadge.vue";
import { fetchMyBusinesses } from "@/api/business.api";
import { useAuthStore } from "@/stores/auth";

const auth = useAuthStore();
const token = computed(() => auth.token as string);

const { data: items, isLoading } = useQuery({
  queryKey: ["my-business"],
  queryFn: () => fetchMyBusinesses(token.value),
  enabled: computed(() => Boolean(token.value)),
});
</script>

<template>
  <div class="space-y-8">
    <div class="flex flex-wrap justify-between gap-4">
      <div>
        <h1 class="text-3xl font-black tracking-tight md:text-5xl">Moje firmy</h1>
        <p class="mt-2 text-lg text-muted-foreground">
          Zgłoszenia do katalogu firm — widoczne po akceptacji redakcji.
        </p>
      </div>
      <AppButton to="/user/business/new">Dodaj firmę</AppButton>
    </div>

    <p v-if="isLoading">Ładowanie…</p>
    <p v-else-if="!items?.length" class="text-muted-foreground">Brak wpisów w katalogu.</p>
    <div v-else class="space-y-3">
      <div v-for="item in items" :key="item.id" class="space-y-2 rounded-xl bg-white p-4 shadow-sm">
        <StatusBadge :status="item.status" />
        <h3 class="font-bold">{{ item.name }}</h3>
        <p class="text-sm text-muted-foreground">{{ item.address }}</p>
      </div>
    </div>
  </div>
</template>
