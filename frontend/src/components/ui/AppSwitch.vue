<script setup lang="ts">
import { cn } from "@/lib/utils";

const props = withDefaults(
  defineProps<{ modelValue?: boolean; label?: string; class?: string }>(),
  { modelValue: false, label: undefined, class: undefined },
);

const emit = defineEmits<{ "update:modelValue": [value: boolean] }>();

function toggle() {
  emit("update:modelValue", !props.modelValue);
}
</script>

<template>
  <button
    type="button"
    role="switch"
    :aria-checked="props.modelValue"
    :class="
      cn(
        'inline-flex h-6 w-11 shrink-0 items-center rounded-full border-2 border-transparent transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2',
        props.modelValue ? 'bg-primary' : 'bg-input',
        props.class,
      )
    "
    @click="toggle"
  >
    <span
      :class="
        cn(
          'pointer-events-none block h-5 w-5 rounded-full bg-background shadow-lg ring-0 transition-transform',
          props.modelValue ? 'translate-x-5' : 'translate-x-0',
        )
      "
    />
  </button>
</template>
