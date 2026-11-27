<script setup lang="ts">
import { computed, ref } from "vue";
import { AlertCircle } from "lucide-vue-next";
import { cn } from "@/lib/utils";

const props = withDefaults(
  defineProps<{
    label: string;
    name: string;
    error?: string;
    hint?: string;
    required?: boolean;
    class?: string;
  }>(),
  { error: "", hint: "", required: false, class: undefined },
);

const touched = ref(false);
const control = ref<HTMLElement | null>(null);

const errorId = computed(() => `${props.name}-error`);
const hintId = computed(() => `${props.name}-hint`);
const showError = computed(() => touched.value && props.error !== "");

// show tells the field it was left or the form was submitted, which is when
// the message appears: never while the reader is still typing the first letter.
function show(): void {
  touched.value = true;
}

function focusControl(): void {
  const element = control.value;
  if (!element) return;
  const focusable = element.querySelector<HTMLElement>("input, textarea, select, [tabindex]") ?? element;
  focusable.focus();
}

defineExpose({ show, focusControl });
</script>

<template>
  <div :class="cn('space-y-1.5', props.class)">
    <label :for="props.name" class="block text-sm font-semibold">
      {{ props.label }}
      <span v-if="props.required" class="text-destructive" aria-hidden="true">*</span>
    </label>

    <div
      ref="control"
      @focusout="show"
      @change="show"
      @blur="show"
    >
      <slot :invalid="showError" :describedby="showError ? errorId : hint ? hintId : undefined" />
    </div>

    <p v-if="showError" :id="errorId" class="flex items-start gap-1.5 text-sm font-medium text-destructive">
      <AlertCircle class="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
      <span>{{ props.error }}</span>
    </p>
    <p v-else-if="props.hint" :id="hintId" class="text-xs text-muted-foreground">{{ props.hint }}</p>
  </div>
</template>
