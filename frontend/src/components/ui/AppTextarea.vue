<script setup lang="ts">
import { cn } from "@/lib/utils";

defineOptions({ inheritAttrs: false });

const props = withDefaults(
  defineProps<{ modelValue?: string; class?: string; invalid?: boolean }>(),
  { modelValue: "", class: undefined, invalid: false },
);

const emit = defineEmits<{ "update:modelValue": [value: string] }>();

function onInput(event: Event) {
  emit("update:modelValue", (event.target as HTMLTextAreaElement).value);
}
</script>

<template>
  <textarea
    :value="props.modelValue"
    :class="
      cn(
        'flex min-h-[80px] w-full rounded-md border bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50',
        props.invalid
          ? 'border-destructive focus-visible:ring-destructive'
          : 'border-input focus-visible:ring-ring',
        props.class,
      )
    "
    v-bind="$attrs"
    @input="onInput"
  />
</template>
