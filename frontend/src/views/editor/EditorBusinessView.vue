<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import AppButton from "@/components/ui/AppButton.vue";
import ModerationQueue from "@/components/cms/ModerationQueue.vue";
import { fetchEditorBusinesses, reviewBusiness } from "@/api/business.api";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";

const FILTERS = [
  { label: "Wszystkie", value: undefined },
  { label: "Oczekujące", value: "PENDING" },
  { label: "Opublikowane", value: "PUBLISHED" },
  { label: "Odrzucone", value: "REJECTED" },
];

const route = useRoute();
const auth = useAuthStore();
const toast = useToastStore();
const queryClient = useQueryClient();

const status = computed(() => (route.query.status as string | undefined) ?? undefined);
const token = computed(() => auth.token as string);

const { data: items, isLoading } = useQuery({
  queryKey: ["editor-business", status],
  queryFn: () => fetchEditorBusinesses(token.value, status.value),
  enabled: computed(() => Boolean(token.value)),
});

const review = useMutation({
  mutationFn: (vars: { id: string; action: "approve" | "reject" }) =>
    reviewBusiness(token.value, vars.id, vars.action),
  onSuccess: (_result, vars) => {
    void queryClient.invalidateQueries({ queryKey: ["editor-business"] });
    void queryClient.invalidateQueries({ queryKey: ["editor-overview"] });
    toast.success(vars.action === "approve" ? "Firma opublikowana." : "Firma odrzucona.");
  },
  onError: (error: Error) => toast.error(error.message),
});
</script>

<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-3xl font-black">Katalog firm</h1>
      <p class="text-muted-foreground">Zatwierdzaj wpisy firm zgłoszone przez użytkowników.</p>
    </div>

    <div class="flex flex-wrap gap-2">
      <AppButton
        v-for="filter in FILTERS"
        :key="filter.label"
        :to="filter.value ? `/editor/business?status=${filter.value}` : '/editor/business'"
        size="sm"
        :variant="status === filter.value ? 'default' : 'outline'"
      >
        {{ filter.label }}
      </AppButton>
    </div>

    <ModerationQueue
      :items="items ?? []"
      :is-loading="isLoading"
      empty-label="Brak firm w tym filtrze."
      :is-pending="review.isPending.value"
      @review="(id, action) => review.mutate({ id, action })"
    />
  </div>
</template>
