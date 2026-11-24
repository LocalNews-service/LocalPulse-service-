<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { Search, SlidersHorizontal, X } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import AppInput from "@/components/ui/AppInput.vue";
import AppSelect from "@/components/ui/AppSelect.vue";
import { CONDITION_OPTIONS, SORT_OPTIONS } from "@/lib/ads";
import type { MarketplaceCategory } from "@/types";

export interface AdsFilterValue {
  search: string;
  category: string;
  city: string;
  minPrice: string;
  maxPrice: string;
  condition: string;
  sortBy: string;
}

const props = defineProps<{
  modelValue: AdsFilterValue;
  categories: MarketplaceCategory[];
  open?: boolean;
}>();

const emit = defineEmits<{
  "update:modelValue": [value: AdsFilterValue];
  reset: [];
}>();

const categoryOptions = computed(() => [
  { value: "", label: "Wszystkie kategorie" },
  ...props.categories.map((category) => ({
    value: category.id,
    label: `${category.name} (${category.adsCount ?? 0})`,
  })),
]);

const conditionOptions = computed(() => [
  { value: "", label: "Dowolny stan" },
  ...CONDITION_OPTIONS.filter((option) => option.value !== "NOT_APPLICABLE").map((option) => ({
    value: option.value,
    label: option.label,
  })),
]);

const local = ref<AdsFilterValue>({ ...props.modelValue });

watch(
  () => props.modelValue,
  (value) => {
    local.value = { ...value };
  },
  { deep: true },
);

function patch(partial: Partial<AdsFilterValue>): void {
  local.value = { ...local.value, ...partial };
  emit("update:modelValue", local.value);
}

function submitSearch(): void {
  patch({ search: local.value.search.trim() });
}
</script>

<template>
  <div
    :class="[
      'sticky top-24 space-y-4 rounded-3xl border bg-card p-4 shadow-sm',
      props.open ? 'block' : 'hidden lg:block',
    ]"
  >
    <div class="flex items-center justify-between">
      <div class="flex items-center gap-2 font-black">
        <SlidersHorizontal class="h-4 w-4" /> Filtry
      </div>
      <button
        type="button"
        class="inline-flex items-center gap-1 text-xs text-muted-foreground hover:text-foreground"
        @click="emit('reset')"
      >
        <X class="h-3 w-3" /> Wyczyść
      </button>
    </div>

    <form class="relative" @submit.prevent="submitSearch">
      <Search class="absolute left-3 top-3 h-4 w-4 text-muted-foreground" />
      <AppInput
        v-model="local.search"
        class="pl-9"
        placeholder="Szukaj ofert…"
        data-testid="ads-filter-search"
        @keydown.enter.prevent="submitSearch"
      />
    </form>

    <AppSelect
      :model-value="local.category"
      :options="categoryOptions"
      @update:model-value="(value) => patch({ category: value })"
    />

    <AppInput
      :model-value="local.city"
      placeholder="Miejscowość"
      @update:model-value="(value) => patch({ city: value })"
    />

    <div class="grid grid-cols-2 gap-2">
      <AppInput
        :model-value="local.minPrice"
        type="number"
        min="0"
        placeholder="Cena od"
        @update:model-value="(value) => patch({ minPrice: value })"
      />
      <AppInput
        :model-value="local.maxPrice"
        type="number"
        min="0"
        placeholder="Cena do"
        @update:model-value="(value) => patch({ maxPrice: value })"
      />
    </div>

    <AppSelect
      :model-value="local.condition"
      :options="conditionOptions"
      @update:model-value="(value) => patch({ condition: value })"
    />

    <AppSelect
      :model-value="local.sortBy"
      :options="SORT_OPTIONS"
      @update:model-value="(value) => patch({ sortBy: value })"
    />

    <AppButton variant="outline" block @click="emit('reset')">Wyczyść filtry</AppButton>
  </div>
</template>
