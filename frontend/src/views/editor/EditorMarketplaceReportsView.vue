<script setup lang="ts">
import { computed } from "vue";
import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { Check, EyeOff, X } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import { fetchEditorReports, updateEditorReport } from "@/api/marketplace.api";
import { reportReasonLabel, reportStatusLabel } from "@/lib/ads";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";
import type { MarketplaceReportStatus } from "@/types";

const auth = useAuthStore();
const toast = useToastStore();
const queryClient = useQueryClient();

const reportsQuery = useQuery({
  queryKey: ["editor", "marketplace", "reports"],
  queryFn: () => fetchEditorReports(auth.token as string),
  staleTime: 15_000,
});

const reports = computed(() => reportsQuery.data.value ?? []);

const updateMutation = useMutation({
  mutationFn: (payload: { id: string; status: MarketplaceReportStatus; hideAd?: boolean }) =>
    updateEditorReport(auth.token as string, payload.id, {
      status: payload.status,
      hideAd: payload.hideAd,
    }),
  onSuccess: () => {
    toast.success("Zgłoszenie zaktualizowane");
    void queryClient.invalidateQueries({ queryKey: ["editor", "marketplace", "reports"] });
  },
  onError: (error: Error) => toast.error(error.message),
});
</script>

<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-2xl font-black">Zgłoszenia naruszeń</h1>
      <p class="mt-1 text-sm text-muted-foreground">
        Zgłoszenia użytkowników dotyczące ogłoszeń: spam, oszustwa i treści niezgodne z prawem.
      </p>
    </div>

    <p v-if="reportsQuery.isLoading.value" class="text-sm text-muted-foreground">Ładowanie…</p>
    <p v-else-if="!reports.length" class="rounded-2xl border border-dashed p-8 text-center text-sm text-muted-foreground">
      Brak zgłoszeń do rozpatrzenia.
    </p>

    <div v-else class="space-y-3">
      <article v-for="report in reports" :key="report.id" class="rounded-2xl border bg-card p-4 shadow-sm">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div class="min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <span class="rounded-md bg-destructive/12 px-2 py-0.5 text-xs font-bold text-destructive">
                {{ reportReasonLabel(report.reason) }}
              </span>
              <span class="text-xs font-semibold text-muted-foreground">{{ reportStatusLabel(report.status) }}</span>
            </div>
            <h2 class="mt-2 font-bold">
              {{ report.ad?.title ?? "Ogłoszenie usunięte" }}
            </h2>
            <p v-if="report.note" class="mt-1 text-sm text-muted-foreground">{{ report.note }}</p>
            <p class="mt-1 text-xs text-muted-foreground">
              Zgłaszający: {{ report.user?.name ?? "—" }} ·
              {{ new Date(report.createdAt).toLocaleString("pl-PL") }}
            </p>
          </div>
          <div class="flex flex-wrap gap-2">
            <AppButton
              v-if="report.status === 'PENDING'"
              size="sm"
              variant="outline"
              :disabled="updateMutation.isPending.value"
              @click="updateMutation.mutate({ id: report.id, status: 'RESOLVED' })"
            >
              <Check class="h-3.5 w-3.5" /> Rozwiąż
            </AppButton>
            <AppButton
              v-if="report.status === 'PENDING'"
              size="sm"
              variant="destructive"
              :disabled="updateMutation.isPending.value"
              @click="updateMutation.mutate({ id: report.id, status: 'RESOLVED', hideAd: true })"
            >
              <EyeOff class="h-3.5 w-3.5" /> Rozwiąż i ukryj ogłoszenie
            </AppButton>
            <AppButton
              v-if="report.status === 'PENDING'"
              size="sm"
              variant="ghost"
              :disabled="updateMutation.isPending.value"
              @click="updateMutation.mutate({ id: report.id, status: 'DISMISSED' })"
            >
              <X class="h-3.5 w-3.5" /> Oddal
            </AppButton>
            <AppButton v-if="report.ad" size="sm" variant="ghost" :to="`/ads/${report.ad.id}`">
              Podgląd
            </AppButton>
          </div>
        </div>
      </article>
    </div>
  </div>
</template>
