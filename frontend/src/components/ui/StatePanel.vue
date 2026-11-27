<script setup lang="ts">
import { AlertTriangle, Inbox } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";

withDefaults(
  defineProps<{
    variant?: "empty" | "error" | "offline";
    title: string;
    description?: string;
    actionLabel?: string;
    to?: string;
  }>(),
  { variant: "empty" },
);

defineEmits<{ action: [] }>();
</script>

<template>
  <div class="rounded-2xl border bg-card p-8 text-center" role="status">
    <component
      :is="variant === 'empty' ? Inbox : AlertTriangle"
      class="mx-auto mb-3 h-8 w-8"
      :class="variant === 'empty' ? 'text-muted-foreground' : 'text-alert'"
    />
    <p class="text-base font-bold">{{ title }}</p>
    <p v-if="description" class="mx-auto mt-1 max-w-md text-sm text-muted-foreground">{{ description }}</p>
    <div class="mt-4 flex flex-wrap justify-center gap-2">
      <AppButton v-if="to" :to="to" variant="outline">{{ actionLabel ?? "Przejdź" }}</AppButton>
      <AppButton v-else-if="actionLabel" @click="$emit('action')">{{ actionLabel }}</AppButton>
      <slot />
    </div>
  </div>
</template>
