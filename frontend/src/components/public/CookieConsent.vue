<script setup lang="ts">
import { onMounted, ref } from "vue";
import AppButton from "@/components/ui/AppButton.vue";
import pl from "@/i18n/pl";

const CONSENT_KEY = "lp_cookie_consent";
const CMP_PUBLISHER_ID = (import.meta.env.VITE_GOOGLE_CMP_PUBLISHER_ID ?? "").trim();

const visible = ref(false);

function loadGoogleCmp(): void {
  if (!CMP_PUBLISHER_ID || document.querySelector('script[data-google-cmp="1"]')) {
    return;
  }
  const script = document.createElement("script");
  script.async = true;
  script.src = `https://fundingchoicesmessages.google.com/i/pub-${CMP_PUBLISHER_ID}?ers=1`;
  script.dataset.googleCmp = "1";
  document.head.appendChild(script);
}

function openPrivacySettings(): void {
  const api = window.__tcfapi;
  if (typeof api === "function") {
    api("displayConsentUi", 2, () => undefined);
    return;
  }
  window.googlefc?.callbackQueue?.push({
    CONSENT_API_READY: () => window.__tcfapi?.("displayConsentUi", 2, () => undefined),
  });
}

function accept(): void {
  localStorage.setItem(CONSENT_KEY, "accepted");
  visible.value = false;
}

onMounted(() => {
  loadGoogleCmp();
  visible.value = !localStorage.getItem(CONSENT_KEY);
});
</script>

<template>
  <button
    v-if="!visible"
    type="button"
    class="fixed bottom-4 left-4 z-40 rounded-lg border bg-card/90 px-3 py-2 text-xs text-muted-foreground underline shadow-sm backdrop-blur hover:text-foreground"
    :aria-label="pl.cookie.settingsLabel"
    @click="openPrivacySettings"
  >
    {{ pl.cookie.settingsShort }}
  </button>

  <div
    v-else
    role="dialog"
    :aria-label="pl.cookie.bannerTitle"
    class="fixed inset-x-0 bottom-0 z-50 border-t border-primary/20 bg-card/95 p-4 shadow-lg backdrop-blur"
  >
    <div class="container mx-auto flex max-w-4xl flex-col gap-4 sm:flex-row sm:items-center">
      <div class="flex-1 text-sm">
        <p class="mb-1 font-semibold">{{ pl.cookie.bannerTitle }}</p>
        <p class="leading-relaxed text-muted-foreground">{{ pl.cookie.bannerBody }}</p>
        <p class="mt-2 text-xs text-muted-foreground">{{ pl.cookie.tcfNotice }}</p>
      </div>
      <div class="flex shrink-0 flex-wrap gap-2">
        <AppButton variant="outline" size="sm" @click="openPrivacySettings">
          {{ pl.cookie.manage }}
        </AppButton>
        <AppButton size="sm" data-testid="cookie-accept" @click="accept">{{ pl.cookie.accept }}</AppButton>
      </div>
    </div>
  </div>
</template>
