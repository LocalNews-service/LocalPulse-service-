<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import AppButton from "@/components/ui/AppButton.vue";
import StatusBadge from "@/components/cms/StatusBadge.vue";
import { fetchEditorSubmissions, reviewSubmission } from "@/api/editor.api";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";

const FILTERS = [
  { label: "Wszystkie", value: undefined },
  { label: "Oczekujące", value: "PENDING" },
  { label: "Zatwierdzone", value: "APPROVED" },
  { label: "Opublikowane", value: "PUBLISHED" },
  { label: "Odrzucone", value: "REJECTED" },
];

const route = useRoute();
const auth = useAuthStore();
const toast = useToastStore();
const queryClient = useQueryClient();

const status = computed(() => (route.query.status as string | undefined) ?? undefined);
const token = computed(() => auth.token as string);

const { data: submissions, isLoading } = useQuery({
  queryKey: ["editor-submissions", status],
  queryFn: () => fetchEditorSubmissions(token.value, status.value),
  enabled: computed(() => Boolean(token.value)),
});

const review = useMutation({
  mutationFn: (vars: { id: string; action: "approve" | "reject" }) =>
    reviewSubmission(token.value, vars.id, vars.action),
  onSuccess: (_result, vars) => {
    void queryClient.invalidateQueries({ queryKey: ["editor-submissions"] });
    void queryClient.invalidateQueries({ queryKey: ["editor-overview"] });
    toast.success(vars.action === "approve" ? "Zgłoszenie zatwierdzone — możesz napisać post." : "Zgłoszenie odrzucone.");
  },
  onError: (error: Error) => toast.error(error.message),
});
</script>

<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-3xl font-black">Weryfikacja zgłoszeń</h1>
      <p class="text-muted-foreground">Zatwierdź zgłoszenie, a następnie przejdź do pisania posta.</p>
    </div>

    <div class="flex flex-wrap gap-2">
      <AppButton
        v-for="filter in FILTERS"
        :key="filter.label"
        :to="filter.value ? `/editor/submissions?status=${filter.value}` : '/editor/submissions'"
        size="sm"
        :variant="status === filter.value ? 'default' : 'outline'"
      >
        {{ filter.label }}
      </AppButton>
    </div>

    <p v-if="isLoading">Ładowanie…</p>
    <p v-else-if="!submissions?.length" class="text-muted-foreground">Brak zgłoszeń w tym filtrze.</p>
    <div v-else class="space-y-4">
      <div
        v-for="submission in submissions"
        :key="submission.id"
        class="flex flex-col justify-between gap-4 rounded-xl bg-white p-6 shadow-sm md:flex-row md:items-center"
      >
        <div class="space-y-2">
          <StatusBadge :status="submission.status" />
          <p class="font-semibold">{{ submission.locationName }}</p>
          <p class="line-clamp-2 text-sm text-muted-foreground">{{ submission.description }}</p>
          <p class="text-xs text-muted-foreground">
            {{ submission.user?.name ?? submission.name }} · {{ submission.user?.email ?? submission.email }} ·
            {{ submission.date }} {{ submission.time }}
          </p>
        </div>
        <div class="flex flex-wrap gap-2">
          <template v-if="submission.statusCode === 'PENDING'">
            <AppButton
              size="sm"
              :disabled="review.isPending.value"
              data-testid="submission-approve"
              @click="review.mutate({ id: submission.id, action: 'approve' })"
            >
              Zatwierdź
            </AppButton>
            <AppButton
              size="sm"
              variant="destructive"
              :disabled="review.isPending.value"
              @click="review.mutate({ id: submission.id, action: 'reject' })"
            >
              Odrzuć
            </AppButton>
          </template>
          <AppButton
            v-if="submission.statusCode === 'APPROVED' || submission.statusCode === 'PUBLISHED'"
            size="sm"
            :to="`/editor/posts/compose/${submission.id}`"
          >
            {{ submission.statusCode === "PUBLISHED" ? "Edytuj post" : "Napisz post" }}
          </AppButton>
          <AppButton v-if="submission.articleLink" size="sm" variant="outline" :to="submission.articleLink">
            Podgląd artykułu
          </AppButton>
        </div>
      </div>
    </div>
  </div>
</template>
