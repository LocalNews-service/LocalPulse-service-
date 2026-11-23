<script setup lang="ts">
import AppButton from "@/components/ui/AppButton.vue";
import { sampleCategories } from "@/data/sample-incidents";

export interface CategoryOption {
  id: string;
  slug: string;
  label: string;
}

const props = withDefaults(
  defineProps<{ selected: string; categories?: CategoryOption[] }>(),
  { categories: () => sampleCategories },
);

const emit = defineEmits<{ select: [id: string] }>();

function isActive(option: CategoryOption): boolean {
  return props.selected === option.id || props.selected === option.slug;
}

function targetFor(option: CategoryOption): string {
  return option.id === "all" ? "/" : `/kategoria/${option.slug}`;
}
</script>

<template>
  <div class="scrollbar-hide flex gap-2 overflow-x-auto py-1">
    <AppButton
      v-for="option in props.categories"
      :key="option.id"
      :to="targetFor(option)"
      size="sm"
      :variant="isActive(option) ? 'default' : 'outline'"
      class="shrink-0 text-xs"
      @click="emit('select', option.id)"
    >
      {{ option.label }}
    </AppButton>
  </div>
</template>
