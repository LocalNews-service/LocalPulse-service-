<script setup lang="ts">
import { X } from "lucide-vue-next";
import { useToastStore } from "@/stores/toast";
import { cn } from "@/lib/utils";

const toast = useToastStore();
</script>

<template>
  <Teleport to="body">
    <div class="pointer-events-none fixed right-4 top-4 z-[200] flex w-full max-w-sm flex-col gap-2">
      <div
        v-for="message in toast.messages"
        :key="message.id"
        :class="
          cn(
            'pointer-events-auto flex items-start justify-between gap-3 rounded-lg border p-4 shadow-lg',
            message.variant === 'destructive' && 'border-destructive/40 bg-destructive text-destructive-foreground',
            message.variant === 'success' && 'border-emerald-300 bg-emerald-50 text-emerald-900',
            message.variant === 'info' && 'border-blue-300 bg-blue-50 text-blue-900',
            message.variant === 'default' && 'bg-background',
          )
        "
        role="status"
      >
        <div>
          <p class="text-sm font-semibold">{{ message.title }}</p>
          <p v-if="message.description" class="mt-1 text-sm opacity-90">{{ message.description }}</p>
        </div>
        <button type="button" aria-label="Zamknij" @click="toast.dismiss(message.id)">
          <X class="h-4 w-4" />
        </button>
      </div>
    </div>
  </Teleport>
</template>
