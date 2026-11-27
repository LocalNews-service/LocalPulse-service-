<script setup lang="ts">
import { computed } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { AlertCircle, Bell, CheckCircle, Clock, Info, Plus } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import StatusBadge from "@/components/cms/StatusBadge.vue";
import { fetchMySubmissions } from "@/api/submissions.api";
import { fetchNotifications } from "@/api/notifications.api";
import { useAuthStore } from "@/stores/auth";
import pl from "@/i18n/pl";

const auth = useAuthStore();
const token = computed(() => auth.token as string);

const { data: submissions, isLoading } = useQuery({
  queryKey: ["my-submissions"],
  queryFn: () => fetchMySubmissions(token.value),
  enabled: computed(() => Boolean(token.value)),
});

const { data: notifications } = useQuery({
  queryKey: ["notifications", "dashboard"],
  queryFn: () => fetchNotifications(token.value, { limit: 5 }),
  enabled: computed(() => Boolean(token.value)),
  staleTime: 20_000,
});

const stats = computed(() => {
  const list = submissions.value ?? [];
  return [
    { label: pl.cms.stats.all, value: list.length, icon: Info, color: "text-primary", bg: "bg-accent" },
    {
      label: pl.cms.stats.published,
      value: list.filter((item) => item.statusCode === "PUBLISHED").length,
      icon: CheckCircle,
      color: "text-success",
      bg: "bg-success/10",
    },
    {
      label: pl.cms.stats.inProgress,
      value: list.filter((item) => item.statusCode === "PENDING" || item.statusCode === "APPROVED").length,
      icon: Clock,
      color: "text-urgent",
      bg: "bg-urgent/10",
    },
    {
      label: pl.cms.stats.rejected,
      value: list.filter((item) => item.statusCode === "REJECTED").length,
      icon: AlertCircle,
      color: "text-destructive",
      bg: "bg-destructive/10",
    },
  ];
});
</script>

<template>
  <div class="space-y-8">
    <div class="flex flex-col gap-6 md:flex-row md:items-end md:justify-between">
      <div class="space-y-1">
        <h1 class="text-3xl font-black tracking-tight text-foreground md:text-5xl">{{ pl.cms.dashboardTitle }}</h1>
        <p class="max-w-2xl text-base font-medium text-muted-foreground md:text-lg">{{ pl.cms.dashboardSubtitle }}</p>
      </div>
      <AppButton to="/user/new" size="lg" class="w-full rounded-2xl md:w-auto">
        {{ pl.cms.newSubmission }} <Plus class="ml-2 h-5 w-5" />
      </AppButton>
    </div>

    <div class="grid grid-cols-2 gap-4 lg:grid-cols-4">
      <div v-for="stat in stats" :key="stat.label" class="rounded-2xl border-none bg-card p-5 shadow-sm">
        <div class="flex items-center gap-4">
          <div :class="`rounded-xl p-3 ${stat.bg}`">
            <component :is="stat.icon" :class="`h-5 w-5 ${stat.color}`" />
          </div>
          <div>
            <p class="text-2xl font-black">{{ stat.value }}</p>
            <p class="text-xs text-muted-foreground">{{ stat.label }}</p>
          </div>
        </div>
      </div>
    </div>

    <div class="rounded-2xl border-none bg-card p-5 shadow-sm">
      <div class="flex items-center justify-between gap-3">
        <div class="flex items-center gap-3">
          <div class="rounded-xl bg-primary/10 p-3 text-primary">
            <Bell class="h-5 w-5" />
          </div>
          <div>
            <h2 class="font-black">Przepływ informacji z redakcją</h2>
            <p class="text-sm text-muted-foreground">
              Decyzje, publikacje i uwagi redaktora trafiają tu automatycznie.
            </p>
          </div>
        </div>
        <span
          v-if="(notifications?.unreadCount ?? 0) > 0"
          class="rounded-full bg-primary px-2.5 py-1 text-xs font-bold text-primary-foreground"
        >
          {{ notifications?.unreadCount }} nowych
        </span>
      </div>

      <div class="mt-4 space-y-2">
        <template v-if="notifications?.items?.length">
          <div v-for="item in notifications.items" :key="item.id" class="rounded-xl border bg-background p-3 text-sm">
            <div class="flex items-start justify-between gap-3">
              <div>
                <p class="font-semibold">{{ item.title }}</p>
                <p class="text-muted-foreground">{{ item.message }}</p>
              </div>
              <span v-if="!item.isRead" class="mt-1 h-2 w-2 rounded-full bg-primary" />
            </div>
            <RouterLink v-if="item.link" :to="item.link" class="pt-2 text-xs font-semibold text-primary hover:underline">
              Przejdź do szczegółów
            </RouterLink>
          </div>
        </template>
        <p v-else class="rounded-xl border border-dashed p-4 text-sm text-muted-foreground">
          Brak nowych komunikatów. Po wysłaniu zgłoszenia redakcja otrzyma alert, a Ty zobaczysz tu kolejne statusy.
        </p>
      </div>
    </div>

    <p v-if="isLoading" class="text-muted-foreground">Ładowanie zgłoszeń…</p>
    <p v-else-if="!submissions?.length" class="text-muted-foreground">{{ pl.mySubmissions.noSubmissionsDesc }}</p>
    <div v-else class="space-y-3">
      <div
        v-for="submission in submissions"
        :key="submission.id"
        class="flex items-center justify-between gap-4 rounded-xl bg-card p-4 shadow-sm"
      >
        <div>
          <StatusBadge :status="submission.status" />
          <p class="mt-2 font-semibold">{{ submission.locationName }}</p>
          <p class="line-clamp-1 text-sm text-muted-foreground">{{ submission.description }}</p>
        </div>
        <AppButton v-if="submission.articleLink" size="sm" variant="outline" :to="submission.articleLink">
          Artykuł
        </AppButton>
      </div>
    </div>
  </div>
</template>
