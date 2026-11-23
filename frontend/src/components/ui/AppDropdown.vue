<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from "vue";
import { cn } from "@/lib/utils";

withDefaults(defineProps<{ align?: "start" | "end"; class?: string; panelClass?: string }>(), {
  align: "end",
  class: undefined,
  panelClass: undefined,
});

const open = ref(false);
const root = ref<HTMLElement | null>(null);

function toggle(): void {
  open.value = !open.value;
}

function close(): void {
  open.value = false;
}

function onDocumentClick(event: MouseEvent): void {
  if (!root.value) return;
  if (!root.value.contains(event.target as Node)) close();
}

function onKeydown(event: KeyboardEvent): void {
  if (event.key === "Escape") close();
}

onMounted(() => {
  document.addEventListener("click", onDocumentClick);
  document.addEventListener("keydown", onKeydown);
});

onBeforeUnmount(() => {
  document.removeEventListener("click", onDocumentClick);
  document.removeEventListener("keydown", onKeydown);
});

defineExpose({ close });
</script>

<template>
  <div ref="root" class="relative inline-block">
    <div :class="$props.class" @click="toggle">
      <slot name="trigger" :open="open" />
    </div>
    <div
      v-if="open"
      :class="
        cn(
          'absolute z-50 mt-2 min-w-56 rounded-md border bg-popover p-1 text-popover-foreground shadow-md',
          $props.align === 'end' ? 'right-0' : 'left-0',
          $props.panelClass,
        )
      "
      role="menu"
      @click="close"
    >
      <slot name="content" :close="close" />
    </div>
  </div>
</template>
