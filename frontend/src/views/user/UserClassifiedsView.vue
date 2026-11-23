<script setup lang="ts">
import { computed } from "vue";
import { useQuery } from "@tanstack/vue-query";
import AppButton from "@/components/ui/AppButton.vue";
import StatusBadge from "@/components/cms/StatusBadge.vue";
import { fetchMyClassifieds } from "@/api/classifieds.api";
import { useAuthStore } from "@/stores/auth";
import pl from "@/i18n/pl";

const auth = useAuthStore();
const token = computed(() => auth.token as string);

const { data: items, isLoading } = useQuery({
  queryKey: ["my-classifieds"],
  queryFn: () => fetchMyClassifieds(token.value),
  enabled: computed(() => Boolean(token.value)),
});
</script>

<template>
  <div class="space-y-8">
    <div class="flex flex-wrap items-start justify-between gap-4">
      <div>
        <h1 class="text-3xl font-black tracking-tight md:text-5xl">Moje ogłoszenia</h1>
        <p class="mt-2 text-lg text-muted-foreground">
          Dodawaj ogłoszenia — po zatwierdzeniu redakcji pojawią się na stronie publicznej.
        </p>
      </div>
      <AppButton to="/user/classifieds/new">Dodaj ogłoszenie</AppButton>
    </div>

    <p v-if="isLoading">Ładowanie…</p>
    <p v-else-if="!items?.length" class="text-muted-foreground">Nie masz jeszcze ogłoszeń.</p>
    <div v-else class="space-y-3">
      <div v-for="item in items" :key="item.id" class="space-y-2 rounded-xl bg-white p-4 shadow-sm">
        <div class="flex justify-between gap-2">
          <StatusBadge :status="item.status" />
          <span class="text-xs text-muted-foreground">{{ item.category }}</span>
        </div>
        <h3 class="font-bold">{{ item.title }}</h3>
        <p class="line-clamp-2 text-sm text-muted-foreground">{{ item.description }}</p>
        <p v-if="item.rejectionNote" class="text-xs text-destructive">{{ item.rejectionNote }}</p>
      </div>
    </div>

    <AppButton variant="outline" to="/ogloszenia">{{ pl.footer.classifiedsLinks[0].label }}</AppButton>
  </div>
</template>
