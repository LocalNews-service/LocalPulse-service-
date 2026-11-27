<script setup lang="ts">
import { cn } from "@/lib/utils";

defineOptions({ inheritAttrs: false });

const props = withDefaults(
  defineProps<{
    modelValue?: string;
    options: { value: string; label: string }[];
    placeholder?: string;
    class?: string;
    invalid?: boolean;
  }>(),
  { modelValue: "", placeholder: undefined, class: undefined, invalid: false },
);

const emit = defineEmits<{ "update:modelValue": [value: string] }>();
</script>

<template>
  <select
    :value="props.modelValue"
    :class="
      cn(
        'flex h-10 w-full rounded-md border bg-background px-3 py-2 text-sm ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50',
        props.invalid
          ? 'border-destructive focus-visible:ring-destructive'
          : 'border-input focus-visible:ring-ring',
        props.class,
      )
    "
    v-bind="$attrs"
    @change="emit('update:modelValue', ($event.target as HTMLSelectElement).value)"
  >
    <option v-if="props.placeholder" value="">{{ props.placeholder }}</option>
    <option v-for="option in props.options" :key="option.value" :value="option.value">
      {{ option.label }}
    </option>
  </select>
</template>
