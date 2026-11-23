<script setup lang="ts">
import PortalBlockRenderer from "@/components/portal/PortalBlockRenderer.vue";
import type { PortalBlock } from "@/types";
import pl from "@/i18n/pl";

defineProps<{ blocks: PortalBlock[] }>();
</script>

<template>
  <nav class="space-y-1 rounded-xl border bg-card p-3">
    <h2 class="px-3 py-2 text-xs font-bold uppercase tracking-wide text-muted-foreground">
      {{ pl.portal.navTitle }}
    </h2>
    <PortalBlockRenderer v-for="block in blocks" :key="block.id" :block="block" />
  </nav>
</template>
