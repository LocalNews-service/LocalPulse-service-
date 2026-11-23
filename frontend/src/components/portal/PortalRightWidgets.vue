<script setup lang="ts">
import PortalBlockRenderer from "@/components/portal/PortalBlockRenderer.vue";
import LiveFeed from "@/components/public/LiveFeed.vue";
import type { PortalBlock } from "@/types";

defineProps<{ blocks: PortalBlock[] }>();
</script>

<template>
  <div class="space-y-6">
    <PortalBlockRenderer v-for="block in blocks" :key="block.id" :block="block" />
    <LiveFeed />
  </div>
</template>
