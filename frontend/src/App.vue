<script setup lang="ts">
import { computed, onMounted } from "vue";
import { useRoute } from "vue-router";
import { useAuthStore } from "@/stores/auth";
import ToastHost from "@/components/ui/ToastHost.vue";
import CookieConsent from "@/components/public/CookieConsent.vue";
import NotificationPrompt from "@/components/public/NotificationPrompt.vue";
import { isCmsRoute } from "@/lib/cms-route";
import { useThemeStore } from "@/stores/theme";

const route = useRoute();
const auth = useAuthStore();
const theme = useThemeStore();

const isCms = computed(() => isCmsRoute(route.path));
const rootClass = computed(() => (isCms.value ? "" : "public-site min-h-screen"));

theme.init();

onMounted(() => {
  void auth.restore();
});
</script>

<template>
  <div :class="rootClass">
    <RouterView />
    <ToastHost />
    <CookieConsent v-if="!isCms" />
    <NotificationPrompt v-if="!isCms" />
  </div>
</template>
