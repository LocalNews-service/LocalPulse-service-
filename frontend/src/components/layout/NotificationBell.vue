<script setup lang="ts">
import { computed } from "vue";
import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { Bell, CheckCheck } from "lucide-vue-next";
import AppDropdown from "@/components/ui/AppDropdown.vue";
import { fetchNotifications, markAllNotificationsRead, markNotificationRead } from "@/api/notifications.api";
import { useAuthStore } from "@/stores/auth";
import { relativeTime } from "@/lib/format";
import { cn } from "@/lib/utils";

const auth = useAuthStore();
const queryClient = useQueryClient();

const enabled = computed(() => auth.isAuthenticated && Boolean(auth.token));

const { data, isLoading } = useQuery({
  queryKey: ["notifications"],
  enabled,
  queryFn: () => fetchNotifications(auth.token as string, { limit: 8 }),
  refetchInterval: 45_000,
  staleTime: 15_000,
});

const markRead = useMutation({
  mutationFn: (id: string) => markNotificationRead(auth.token as string, id),
  onSuccess: () => queryClient.invalidateQueries({ queryKey: ["notifications"] }),
});

const markAll = useMutation({
  mutationFn: () => markAllNotificationsRead(auth.token as string),
  onSuccess: () => queryClient.invalidateQueries({ queryKey: ["notifications"] }),
});

const unread = computed(() => data.value?.unreadCount ?? 0);
const items = computed(() => data.value?.items ?? []);
</script>

<template>
  <AppDropdown v-if="auth.isAuthenticated" panel-class="w-80">
    <template #trigger>
      <button
        type="button"
        class="relative inline-flex h-9 w-9 items-center justify-center rounded-md hover:bg-accent"
        aria-label="Powiadomienia"
        data-testid="notification-bell"
      >
        <Bell class="h-4 w-4" />
        <span
          v-if="unread > 0"
          class="absolute -right-0.5 -top-0.5 min-w-4 rounded-full bg-alert px-1 text-[10px] font-bold leading-4 text-alert-foreground"
        >
          {{ unread > 9 ? "9+" : unread }}
        </span>
      </button>
    </template>
    <template #content>
      <div class="flex items-center justify-between px-2 py-1.5">
        <span class="text-sm font-semibold">Powiadomienia</span>
        <button
          v-if="unread > 0"
          type="button"
          class="inline-flex items-center gap-1 rounded-sm px-2 py-1 text-xs hover:bg-accent disabled:opacity-50"
          :disabled="markAll.isPending.value"
          @click.stop="markAll.mutate()"
        >
          <CheckCheck class="h-3.5 w-3.5" />
          Oznacz jako przeczytane
        </button>
      </div>
      <div class="-mx-1 my-1 h-px bg-border" />
      <div v-if="isLoading" class="p-4 text-sm text-muted-foreground">Ładowanie…</div>
      <div v-else-if="items.length === 0" class="p-4 text-sm text-muted-foreground">
        Brak powiadomień. Gdy redakcja zareaguje na zgłoszenie, zobaczysz to tutaj.
      </div>
      <RouterLink
        v-for="item in items"
        v-else
        :key="item.id"
        :to="item.link ?? '/user'"
        class="block w-full rounded-sm px-3 py-2 hover:bg-accent"
        @click="!item.isRead && markRead.mutate(item.id)"
      >
        <div class="flex gap-2">
          <span :class="cn('mt-1 h-2 w-2 shrink-0 rounded-full', item.isRead ? 'bg-muted' : 'bg-primary')" />
          <div class="min-w-0">
            <p class="line-clamp-1 text-sm font-semibold">{{ item.title }}</p>
            <p class="line-clamp-2 text-xs text-muted-foreground">{{ item.message }}</p>
            <p class="mt-1 text-[10px] uppercase tracking-wide text-muted-foreground/80">
              {{ relativeTime(item.createdAt) }}
            </p>
          </div>
        </div>
      </RouterLink>
    </template>
  </AppDropdown>
</template>
