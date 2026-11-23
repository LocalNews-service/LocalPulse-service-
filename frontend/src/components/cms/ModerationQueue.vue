<script setup lang="ts">
import AppButton from "@/components/ui/AppButton.vue";
import StatusBadge from "@/components/cms/StatusBadge.vue";

export interface ModerationItem {
  id: string;
  status: string;
  statusCode?: string;
  title?: string;
  name?: string;
  location?: string;
  locationName?: string;
  description: string;
  user?: { name?: string; email?: string };
}

const props = defineProps<{
  items: ModerationItem[];
  isLoading: boolean;
  emptyLabel: string;
  isPending: boolean;
  composeHref?: (id: string) => string;
}>();

const emit = defineEmits<{ review: [id: string, action: "approve" | "reject"] }>();

function heading(item: ModerationItem): string {
  return item.title ?? item.name ?? item.locationName ?? item.location ?? "Wpis";
}
</script>

<template>
  <p v-if="props.isLoading">Ładowanie…</p>
  <p v-else-if="props.items.length === 0" class="text-muted-foreground">{{ props.emptyLabel }}</p>
  <div v-else class="space-y-3">
    <div v-for="item in props.items" :key="item.id" class="space-y-3 rounded-xl border bg-white p-4 shadow-sm">
      <div class="flex flex-wrap justify-between gap-2">
        <StatusBadge :status="item.status" />
        <span v-if="item.user" class="text-xs text-muted-foreground">{{ item.user.name ?? item.user.email }}</span>
      </div>
      <h3 class="font-bold">{{ heading(item) }}</h3>
      <p class="line-clamp-3 text-sm text-muted-foreground">{{ item.description }}</p>
      <p v-if="item.location ?? item.locationName" class="text-xs text-muted-foreground">
        {{ item.location ?? item.locationName }}
      </p>
      <div class="flex flex-wrap gap-2">
        <template v-if="item.statusCode === 'PENDING'">
          <AppButton size="sm" :disabled="props.isPending" @click="emit('review', item.id, 'approve')">
            Zatwierdź
          </AppButton>
          <AppButton size="sm" variant="outline" :disabled="props.isPending" @click="emit('review', item.id, 'reject')">
            Odrzuć
          </AppButton>
        </template>
        <AppButton
          v-if="props.composeHref && item.statusCode === 'APPROVED'"
          size="sm"
          variant="secondary"
          :to="props.composeHref(item.id)"
        >
          Napisz post
        </AppButton>
      </div>
    </div>
  </div>
</template>
