<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import { useQuery } from "@tanstack/vue-query";
import { ArrowLeft, MapPin } from "lucide-vue-next";
import StatusBadge from "@/components/cms/StatusBadge.vue";
import { fetchSubmission } from "@/api/submissions.api";
import { useAuthStore } from "@/stores/auth";

const route = useRoute();
const auth = useAuthStore();
const id = computed(() => String(route.params.id ?? ""));
const token = computed(() => auth.token as string);

const { data, isLoading, isError } = useQuery({
  queryKey: ["submission", id],
  enabled: computed(() => Boolean(id.value && token.value)),
  queryFn: () => fetchSubmission(token.value, id.value),
});
</script>

<template>
  <div class="max-w-2xl space-y-6">
    <RouterLink to="/user/history" class="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-primary">
      <ArrowLeft class="h-4 w-4" />
      Historia zgłoszeń
    </RouterLink>

    <p v-if="isLoading">Ładowanie…</p>
    <p v-else-if="isError || !data">Nie znaleziono zgłoszenia.</p>

    <template v-else>
      <div class="flex items-start justify-between gap-4">
        <h1 class="text-2xl font-black">Szczegóły zgłoszenia</h1>
        <StatusBadge :status="data.status" />
      </div>

      <div class="space-y-4 rounded-xl bg-white p-6 shadow-sm">
        <p class="flex items-center gap-2 font-semibold">
          <MapPin class="h-4 w-4" />
          {{ data.locationName }}
        </p>
        <p class="text-sm text-muted-foreground">{{ data.date }} {{ data.time }}</p>
        <p class="leading-relaxed">{{ data.description }}</p>
        <p v-if="data.rejectionNote" class="border-t pt-4 text-sm text-destructive">{{ data.rejectionNote }}</p>
        <RouterLink
          v-if="data.articleLink"
          :to="data.articleLink"
          class="text-sm font-semibold text-primary hover:underline"
        >
          Zobacz opublikowany artykuł
        </RouterLink>
        <div v-if="data.images?.length" class="grid grid-cols-2 gap-2 pt-2">
          <img
            v-for="(url, index) in data.images"
            :key="index"
            :src="url"
            alt=""
            class="aspect-video w-full rounded-lg object-cover"
          />
        </div>
      </div>
    </template>
  </div>
</template>
