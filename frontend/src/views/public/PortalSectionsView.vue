<script setup lang="ts">
import { computed } from "vue";
import { useQuery } from "@tanstack/vue-query";
import PortalLeftNav from "@/components/portal/PortalLeftNav.vue";
import PortalRightWidgets from "@/components/portal/PortalRightWidgets.vue";
import { fetchPortalBlocks } from "@/api/portal.api";
import type { PortalBlock } from "@/types";
import { useSeo } from "@/composables/useSeo";
import pl from "@/i18n/pl";

useSeo({ title: pl.portal.pageTitle, description: pl.portal.pageDescription, type: "website" });

const { data: blocks } = useQuery({ queryKey: ["portal-blocks"], queryFn: fetchPortalBlocks });

const left = computed(() => (blocks.value ?? []).filter((block) => block.position === "left"));
const right = computed(() => (blocks.value ?? []).filter((block) => block.position === "right"));
const covers = computed(() => right.value.filter((block) => block.type === "magazine_cover"));
const widgets = computed(() => right.value.filter((block) => block.type !== "magazine_cover"));

function coverImage(block: PortalBlock): string | null {
  const payload = block.payload as { imageUrl?: string } | null;
  return payload?.imageUrl ?? null;
}
</script>

<template>
  <main class="container flex-1 py-8">
    <h1 class="mb-2 text-2xl font-black">{{ pl.portal.pageTitle }}</h1>
    <p class="mb-8 text-sm text-muted-foreground">{{ pl.portal.pageDescription }}</p>

    <div class="grid grid-cols-1 gap-8 lg:grid-cols-12">
      <div class="lg:col-span-3">
        <PortalLeftNav :blocks="left" />
      </div>

      <div class="space-y-6 lg:col-span-6">
        <section class="rounded-xl border bg-card p-6">
          <h2 class="mb-4 text-lg font-bold">{{ pl.portal.centerTitle }}</h2>
          <p class="text-sm leading-relaxed text-muted-foreground">{{ pl.portal.centerBody }}</p>
        </section>

        <section v-reveal="{ preset: 'stagger-list' }" class="grid grid-cols-2 gap-4 sm:grid-cols-3">
          <div v-for="block in covers" :key="block.id" class="col-span-1">
            <a :href="block.href ?? '#'" class="block overflow-hidden rounded-lg border transition hover:shadow-md">
              <img
                v-if="coverImage(block)"
                :src="coverImage(block) as string"
                :alt="block.label"
                class="aspect-[3/4] w-full object-cover"
              />
              <div
                v-else
                class="flex aspect-[3/4] items-center justify-center bg-accent p-2 text-center text-xs font-semibold text-accent-foreground"
              >
                {{ block.label }}
              </div>
            </a>
          </div>
        </section>
      </div>

      <div class="lg:col-span-3">
        <PortalRightWidgets :blocks="widgets" />
      </div>
    </div>
  </main>
</template>
