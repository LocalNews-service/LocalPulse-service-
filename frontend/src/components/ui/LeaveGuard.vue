<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { AlertTriangle } from "lucide-vue-next";
import { setConfirm } from "@/lib/unsaved";

const props = withDefaults(
  defineProps<{
    title: string;
    description?: string;
    message?: string;
    confirmLabel?: string;
    cancelLabel?: string;
  }>(),
  {
    description: undefined,
    message: "Masz niezapisane zmiany. Wyjście z tej strony je usunie.",
    confirmLabel: "Wyjdź bez zapisywania",
    cancelLabel: "Zostań",
  },
);

const emit = defineEmits<{ confirm: []; cancel: [] }>();

const open = ref(false);
let pendingLeave: (() => void) | null = null;

const descriptionId = computed(() => "leave-guard-description");

function ask(): boolean {
  return window.confirm(props.message);
}

function onBeforeUnload(event: BeforeUnloadEvent): void {
  event.preventDefault();
  event.returnValue = "";
}

// guard returns a router guard result: it asks before leaving a dirty form.
function guard(): boolean {
  pendingLeave = null;
  return ask();
}

function onKeydown(event: KeyboardEvent): void {
  if (event.key === "Escape" && open.value) close();
}

function close(): void {
  open.value = false;
  pendingLeave = null;
  emit("cancel");
}

function confirmLeave(): void {
  const run = pendingLeave;
  open.value = false;
  pendingLeave = null;
  emit("confirm");
  run?.();
}

onMounted(() => {
  setConfirm(ask);
  window.addEventListener("beforeunload", onBeforeUnload);
  window.addEventListener("keydown", onKeydown);
});

onBeforeUnmount(() => {
  setConfirm(null);
  window.removeEventListener("beforeunload", onBeforeUnload);
  window.removeEventListener("keydown", onKeydown);
});

defineExpose({ ask, guard });
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="fixed inset-0 z-[120] grid place-items-center bg-foreground/40 p-4"
      role="dialog"
      aria-modal="true"
      :aria-describedby="descriptionId"
    >
      <div class="w-full max-w-md rounded-2xl border bg-card p-6 shadow-xl">
        <p class="flex items-center gap-2 text-lg font-black">
          <AlertTriangle class="h-5 w-5 text-alert" aria-hidden="true" />
          {{ props.title }}
        </p>
        <p :id="descriptionId" class="mt-2 text-sm text-muted-foreground">{{ props.message }}</p>
        <div class="mt-5 flex flex-wrap justify-end gap-2">
          <button type="button" class="rounded-lg border px-4 py-2 text-sm font-semibold" @click="close">
            {{ props.cancelLabel }}
          </button>
          <button
            type="button"
            class="rounded-lg bg-destructive px-4 py-2 text-sm font-semibold text-destructive-foreground"
            @click="confirmLeave"
          >
            {{ props.confirmLabel }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
