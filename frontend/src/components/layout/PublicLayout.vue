<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import SiteHeader from "@/components/layout/SiteHeader.vue";
import SiteFooter from "@/components/layout/SiteFooter.vue";
import SectionRail from "@/components/public/SectionRail.vue";

const route = useRoute();
const showChrome = computed(() => !route.meta.bare);
</script>

<template>
  <div class="flex min-h-screen flex-col bg-background">
    <SiteHeader v-if="showChrome" />
    <SectionRail v-if="showChrome" />
    <main class="flex-1">
      <RouterView />
    </main>
    <SiteFooter v-if="showChrome" />
  </div>
</template>
