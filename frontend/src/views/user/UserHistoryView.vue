<script setup lang="ts">
import { computed } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { Calendar, MapPin } from "lucide-vue-next";
import StatusBadge from "@/components/cms/StatusBadge.vue";
import { fetchMySubmissions } from "@/api/submissions.api";
import { useAuthStore } from "@/stores/auth";
import pl from "@/i18n/pl";

const auth = useAuthStore();
const token = computed(() => auth.token as string);

const { data: submissions, isLoading } = useQuery({
  queryKey: ["my-submissions"],
  queryFn: () => fetchMySubmissions(token.value),
  enabled: computed(() => Boolean(token.value)),
});
</script>

<template>
  <div class="space-y-8">
    <div class="space-y-1">
      <h1 class="text-3xl font-black tracking-tight text-foreground md:text-5xl">{{ pl.cms.historyTitle }}</h1>
      <p class="text-lg text-muted-foreground">{{ pl.cms.historySubtitle }}</p>
    </div>

    <p v-if="isLoading">Ładowanie…</p>
    <p v-else-if="!submissions?.length" class="text-muted-foreground">{{ pl.mySubmissions.noSubmissionsDesc }}</p>
    <div v-else class="space-y-3">
      <div
        v-for="submission in submissions"
        :key="submission.id"
        class="space-y-2 rounded-xl bg-card p-4 shadow-sm transition-colors hover:border-primary/20"
      >
        <div class="flex items-start justify-between gap-2">
          <StatusBadge :status="submission.status" />
          <span class="flex items-center gap-1 text-xs text-muted-foreground">
            <Calendar class="h-3 w-3" />
            {{ submission.date }} {{ submission.time }}
          </span>
        </div>
        <p class="flex items-center gap-1 font-semibold">
          <MapPin class="h-4 w-4" />
          {{ submission.locationName }}
        </p>
        <p class="line-clamp-2 text-sm text-muted-foreground">{{ submission.description }}</p>
        <RouterLink :to="`/user/history/${submission.id}`" class="text-sm font-semibold text-primary hover:underline">
          Szczegóły zgłoszenia
        </RouterLink>
      </div>
    </div>
  </div>
</template>
