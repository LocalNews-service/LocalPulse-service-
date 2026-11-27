<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useRoute } from "vue-router";
import SiteHeader from "@/components/layout/SiteHeader.vue";
import SiteFooter from "@/components/layout/SiteFooter.vue";
import SectionRail from "@/components/public/SectionRail.vue";
import MobileBottomNav from "@/components/layout/MobileBottomNav.vue";
import { useWebVitals } from "@/composables/useWebVitals";

useWebVitals();

const route = useRoute();
const showChrome = computed(() => !route.meta.bare);
const offline = ref(false);

function syncOnline(): void {
  offline.value = typeof navigator !== "undefined" && !navigator.onLine;
}

onMounted(() => {
  syncOnline();
  window.addEventListener("online", syncOnline);
  window.addEventListener("offline", syncOnline);
});

onBeforeUnmount(() => {
  window.removeEventListener("online", syncOnline);
  window.removeEventListener("offline", syncOnline);
});
</script>

<template>
  <div class="flex min-h-screen flex-col bg-background">
    <a
      v-if="showChrome"
      href="#tresc"
      class="sr-only focus:not-sr-only focus:fixed focus:left-4 focus:top-4 focus:z-[200] focus:rounded-lg focus:bg-primary focus:px-4 focus:py-2 focus:text-sm focus:font-semibold focus:text-primary-foreground"
    >
      Przejdź do treści
    </a>
    <SiteHeader v-if="showChrome" />
    <SectionRail v-if="showChrome" />
    <div
      v-if="offline"
      role="alert"
      class="bg-alert px-4 py-2 text-center text-sm font-semibold text-alert-foreground"
    >
      Brak połączenia z internetem — pokazujemy ostatnio wczytane dane.
    </div>
    <main id="tresc" tabindex="-1" class="flex-1 outline-none">
      <RouterView />
    </main>
    <SiteFooter v-if="showChrome" class="pb-16 md:pb-0" />
    <MobileBottomNav v-if="showChrome" />
  </div>
</template>
