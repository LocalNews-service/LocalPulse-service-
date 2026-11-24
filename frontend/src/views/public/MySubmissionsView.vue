<script setup lang="ts">
import { computed } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { ArrowRight, FileText } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import StatusBadge from "@/components/cms/StatusBadge.vue";
import { fetchMySubmissions } from "@/api/submissions.api";
import { useSeo } from "@/composables/useSeo";
import { useAuthStore } from "@/stores/auth";

const auth = useAuthStore();

useSeo({
  title: "Moje zgłoszenia",
  description: "Status zgłoszeń przekazanych redakcji.",
  url: "/moje-zgloszenia",
});

const submissionsQuery = useQuery({
  queryKey: ["submissions", "mine"],
  queryFn: () => fetchMySubmissions(auth.token as string),
  enabled: computed(() => Boolean(auth.token)),
});

const submissions = computed(() => submissionsQuery.data.value ?? []);
</script>

<template>
  <div class="container max-w-3xl py-8">
    <div class="mb-6 flex flex-wrap items-end justify-between gap-3">
      <div>
        <h1 class="text-3xl font-black">Moje zgłoszenia</h1>
        <p class="mt-2 text-muted-foreground">Zgłoszenia zdarzeń i ich status w redakcji.</p>
      </div>
      <AppButton to="/zglos">Nowe zgłoszenie</AppButton>
    </div>

    <p v-if="submissionsQuery.isLoading.value" class="text-muted-foreground">Ładowanie…</p>
    <div v-else-if="!submissions.length" class="rounded-3xl border border-dashed p-10 text-center">
      <FileText class="mx-auto mb-3 h-9 w-9 text-muted-foreground" />
      <h2 class="text-lg font-black">Brak zgłoszeń</h2>
      <p class="mt-2 text-sm text-muted-foreground">Zgłoś zdarzenie ze swojej okolicy.</p>
      <AppButton class="mt-4" variant="outline" to="/zglos">Zgłoś zdarzenie</AppButton>
    </div>

    <div v-else class="space-y-3">
      <RouterLink
        v-for="item in submissions"
        :key="item.id"
        :to="`/user/history/${item.id}`"
        class="block rounded-2xl border bg-card p-4 shadow-sm transition hover:border-primary"
      >
        <div class="flex items-center justify-between gap-2">
          <StatusBadge :status="item.status" />
          <span class="text-xs text-muted-foreground">{{ new Date(item.createdAt).toLocaleDateString("pl-PL") }}</span>
        </div>
        <h2 class="mt-2 font-bold">{{ item.locationName }}</h2>
        <p class="line-clamp-2 text-sm text-muted-foreground">{{ item.description }}</p>
        <p v-if="item.rejectionNote" class="mt-1 text-xs font-semibold text-destructive">
          {{ item.rejectionNote }}
        </p>
        <span class="mt-2 inline-flex items-center gap-1 text-xs font-semibold text-primary">
          Szczegóły <ArrowRight class="h-3 w-3" />
        </span>
      </RouterLink>
    </div>
  </div>
</template>
