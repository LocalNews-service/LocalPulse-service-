<script setup lang="ts">
import { computed } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { Building2, CheckCircle, ClipboardList, FileText, Megaphone, Users, type LucideIcon } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import { fetchEditorOverview } from "@/api/editor.api";
import { useAuthStore } from "@/stores/auth";

interface StatCard {
  label: string;
  value: number;
  icon: LucideIcon;
  href: string;
  color: string;
  bg: string;
}

const auth = useAuthStore();
const token = computed(() => auth.token as string);

const { data, isLoading } = useQuery({
  queryKey: ["editor-overview"],
  queryFn: () => fetchEditorOverview(token.value),
  enabled: computed(() => Boolean(token.value)),
});

const stats = computed<StatCard[]>(() => {
  const overview = data.value as (typeof data.value & { classifiedsPending?: number; businessPending?: number }) | undefined;
  return [
    { label: "Oczekujące zgłoszenia", value: overview?.pending ?? 0, icon: ClipboardList, href: "/editor/submissions?status=PENDING", color: "text-amber-600", bg: "bg-amber-50" },
    { label: "Zatwierdzone", value: overview?.approved ?? 0, icon: CheckCircle, href: "/editor/submissions?status=APPROVED", color: "text-blue-600", bg: "bg-blue-50" },
    { label: "Opublikowane posty", value: overview?.posts ?? 0, icon: FileText, href: "/editor/posts", color: "text-emerald-600", bg: "bg-emerald-50" },
    { label: "Użytkownicy", value: overview?.users ?? 0, icon: Users, href: "/editor/users", color: "text-violet-600", bg: "bg-violet-50" },
    { label: "Ogłoszenia do moderacji", value: overview?.classifiedsPending ?? 0, icon: Megaphone, href: "/editor/classifieds?status=PENDING", color: "text-orange-600", bg: "bg-orange-50" },
    { label: "Firmy do moderacji", value: overview?.businessPending ?? 0, icon: Building2, href: "/editor/business?status=PENDING", color: "text-cyan-600", bg: "bg-cyan-50" },
  ];
});
</script>

<template>
  <div class="space-y-8">
    <div>
      <h1 class="text-3xl font-black tracking-tight text-slate-900 md:text-5xl">Panel redakcji</h1>
      <p class="mt-2 text-lg text-slate-500">Weryfikuj zgłoszenia, publikuj artykuły i zarządzaj treścią.</p>
    </div>

    <p v-if="isLoading" class="text-muted-foreground">Ładowanie statystyk…</p>
    <div v-else class="grid grid-cols-2 gap-4 lg:grid-cols-3">
      <div v-for="stat in stats" :key="stat.label" class="rounded-2xl bg-white p-6 shadow-sm">
        <div :class="`mb-4 inline-flex rounded-xl p-3 ${stat.bg} ${stat.color}`">
          <component :is="stat.icon" class="h-6 w-6" />
        </div>
        <p class="text-3xl font-black">{{ stat.value }}</p>
        <p class="mt-1 text-sm text-muted-foreground">{{ stat.label }}</p>
        <AppButton :to="stat.href" variant="ghost" size="sm" class="mt-2 px-0 text-primary">Zobacz</AppButton>
      </div>
    </div>
  </div>
</template>
