<script setup lang="ts">
import { computed } from "vue";
import { useQuery } from "@tanstack/vue-query";
import StatusBadge from "@/components/cms/StatusBadge.vue";
import { fetchEditorUsers } from "@/api/editor.api";
import { useAuthStore } from "@/stores/auth";

const auth = useAuthStore();
const token = computed(() => auth.token as string);

const { data: users, isLoading } = useQuery({
  queryKey: ["editor-users"],
  queryFn: () => fetchEditorUsers(token.value),
  enabled: computed(() => Boolean(token.value)),
});
</script>

<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-3xl font-black">Użytkownicy</h1>
      <p class="text-muted-foreground">Zarejestrowani użytkownicy i ich zgłoszenia.</p>
    </div>

    <p v-if="isLoading">Ładowanie…</p>
    <div v-else class="space-y-4">
      <div v-for="user in users ?? []" :key="user.id" class="space-y-4 rounded-xl bg-white p-6 shadow-sm">
        <div class="flex items-start justify-between gap-4">
          <div>
            <p class="text-lg font-bold">{{ user.name }}</p>
            <p class="text-sm text-muted-foreground">{{ user.email }}</p>
          </div>
          <span class="rounded-full bg-slate-100 px-3 py-1 text-sm font-semibold">
            {{ user.submissionsCount }} zgłoszeń
          </span>
        </div>

        <ul v-if="user.recentSubmissions.length > 0" class="space-y-2 border-t pt-4">
          <li
            v-for="submission in user.recentSubmissions"
            :key="submission.id"
            class="flex flex-wrap items-center justify-between gap-2 text-sm"
          >
            <span class="line-clamp-1 flex-1">{{ submission.locationName }}</span>
            <StatusBadge :status="submission.status" />
          </li>
        </ul>
        <p v-else class="text-sm text-muted-foreground">Brak zgłoszeń.</p>
      </div>
    </div>
  </div>
</template>
