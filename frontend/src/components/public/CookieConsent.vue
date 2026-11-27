<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { Cookie, Settings2, X } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import { COOKIE_PURPOSES, saveConsent, type ConsentPurposes } from "@/api/consent.api";
import pl from "@/i18n/pl";

const CONSENT_KEY = "lp_cookie_consent";
const VISITOR_KEY = "lp_visitor_id";
const POLICY_VERSION = "tcf-2025-01";
const OPEN_EVENT = "lp:open-cookie-settings";

const CMP_PUBLISHER_ID = (import.meta.env.VITE_GOOGLE_CMP_PUBLISHER_ID ?? "").trim();

const bannerVisible = ref(false);
const panelOpen = ref(false);
const choices = ref<ConsentPurposes>(allPurposes(false));
const saving = ref(false);

const allAccepted = computed(() => COOKIE_PURPOSES.every((purpose) => choices.value[purpose.key]));

function allPurposes(granted: boolean): ConsentPurposes {
  return Object.fromEntries(COOKIE_PURPOSES.map((purpose) => [purpose.key, purpose.required || granted]));
}

function visitorId(): string {
  const existing = localStorage.getItem(VISITOR_KEY);
  if (existing) return existing;
  const created = crypto.randomUUID();
  localStorage.setItem(VISITOR_KEY, created);
  return created;
}

function loadGoogleCmp(): void {
  if (!CMP_PUBLISHER_ID || document.querySelector('script[data-google-cmp="1"]')) return;
  const script = document.createElement("script");
  script.async = true;
  script.src = `https://fundingchoicesmessages.google.com/i/pub-${CMP_PUBLISHER_ID}?ers=1`;
  script.dataset.googleCmp = "1";
  document.head.appendChild(script);
}

async function persist(purposes: ConsentPurposes): Promise<void> {
  saving.value = true;
  try {
    await saveConsent(visitorId(), purposes, POLICY_VERSION);
    localStorage.setItem(CONSENT_KEY, JSON.stringify({ purposes, savedAt: Date.now(), version: POLICY_VERSION }));
    applyToTcf(purposes);
  } catch {
    localStorage.setItem(CONSENT_KEY, JSON.stringify({ purposes, savedAt: Date.now(), version: POLICY_VERSION, pendingSync: true }));
  } finally {
    saving.value = false;
    bannerVisible.value = false;
    panelOpen.value = false;
  }
}

// A decision taken in our panel is handed to the TCF CMP, which owns the
// vendor-level signals; our own record stays the source for the categories.
function applyToTcf(purposes: ConsentPurposes): void {
  window.dispatchEvent(new CustomEvent("lp:consent-changed", { detail: purposes }));
}

function acceptAll(): void {
  choices.value = allPurposes(true);
  void persist(choices.value);
}

function rejectAll(): void {
  choices.value = allPurposes(false);
  void persist(choices.value);
}

function saveChoices(): void {
  void persist({ ...choices.value, necessary: true });
}

function openPanel(): void {
  panelOpen.value = true;
}

function readStored(): void {
  const raw = localStorage.getItem(CONSENT_KEY);
  if (!raw) {
    bannerVisible.value = true;
    return;
  }
  try {
    const parsed = JSON.parse(raw) as { purposes?: ConsentPurposes };
    if (parsed.purposes) choices.value = { ...allPurposes(false), ...parsed.purposes, necessary: true };
  } catch {
    bannerVisible.value = true;
  }
}

onMounted(() => {
  loadGoogleCmp();
  readStored();
  window.addEventListener(OPEN_EVENT, openPanel);
});

onBeforeUnmount(() => {
  window.removeEventListener(OPEN_EVENT, openPanel);
});

defineExpose({ openPanel });
</script>

<template>
  <button
    v-if="!bannerVisible && !panelOpen"
    type="button"
    class="fixed bottom-20 left-4 z-40 inline-flex items-center gap-1.5 rounded-lg border bg-card/90 px-3 py-2 text-xs text-muted-foreground shadow-sm backdrop-blur hover:text-foreground md:bottom-4"
    :aria-label="pl.cookie.settingsLabel"
    data-testid="cookie-settings-shortcut"
    @click="openPanel"
  >
    <Settings2 class="h-3.5 w-3.5" aria-hidden="true" />
    {{ pl.cookie.settingsShort }}
  </button>

  <div
    v-if="bannerVisible"
    role="dialog"
    aria-modal="false"
    :aria-label="pl.cookie.bannerTitle"
    class="fixed inset-x-0 bottom-16 z-50 border-t border-primary/20 bg-card/95 p-4 shadow-lg backdrop-blur md:bottom-0"
  >
    <div class="container mx-auto flex max-w-4xl flex-col gap-4 sm:flex-row sm:items-center">
      <div class="flex-1 text-sm">
        <p class="mb-1 flex items-center gap-2 font-semibold">
          <Cookie class="h-4 w-4" aria-hidden="true" />
          {{ pl.cookie.bannerTitle }}
        </p>
        <p class="leading-relaxed text-muted-foreground">{{ pl.cookie.bannerBody }}</p>
        <p class="mt-2 text-xs text-muted-foreground">
          {{ pl.cookie.tcfNotice }} · Wersja polityki: {{ POLICY_VERSION }}
        </p>
      </div>
      <div class="flex shrink-0 flex-wrap gap-2">
        <AppButton variant="ghost" size="sm" data-testid="cookie-reject" @click="rejectAll">Tylko niezbędne</AppButton>
        <AppButton variant="outline" size="sm" data-testid="cookie-manage" @click="openPanel">
          {{ pl.cookie.manage }}
        </AppButton>
        <AppButton size="sm" data-testid="cookie-accept" :disabled="saving" @click="acceptAll">
          {{ pl.cookie.accept }}
        </AppButton>
      </div>
    </div>
  </div>

  <div v-if="panelOpen" class="fixed inset-0 z-[60] flex items-end justify-center bg-slate-950/50 p-0 sm:items-center sm:p-4">
    <section
      role="dialog"
      aria-modal="true"
      aria-labelledby="cookie-panel-title"
      class="max-h-[90vh] w-full max-w-xl overflow-y-auto rounded-t-3xl bg-card p-6 shadow-2xl sm:rounded-3xl"
      data-testid="cookie-panel"
    >
      <header class="flex items-start justify-between gap-3">
        <div>
          <h2 id="cookie-panel-title" class="text-xl font-black">Twoje zgody</h2>
          <p class="mt-1 text-sm text-muted-foreground">
            Wybierz, na co się zgadzasz. Zgodę możesz zmienić w każdej chwili w stopce.
          </p>
        </div>
        <button type="button" class="rounded-full p-1 hover:bg-muted" aria-label="Zamknij" @click="panelOpen = false">
          <X class="h-5 w-5" aria-hidden="true" />
        </button>
      </header>

      <ul class="mt-5 space-y-3">
        <li v-for="purpose in COOKIE_PURPOSES" :key="purpose.key" class="rounded-2xl border p-4">
          <label class="flex items-start gap-3">
            <input
              v-model="choices[purpose.key]"
              type="checkbox"
              :disabled="purpose.required"
              class="mt-1 h-4 w-4 rounded border-muted"
            />
            <span>
              <span class="block text-sm font-bold">{{ purpose.label }}</span>
              <span class="mt-0.5 block text-xs text-muted-foreground">{{ purpose.description }}</span>
            </span>
          </label>
        </li>
      </ul>

      <div class="mt-5 flex flex-wrap justify-end gap-2">
        <AppButton variant="outline" size="sm" @click="rejectAll">Odrzuć wszystkie</AppButton>
        <AppButton variant="outline" size="sm" @click="acceptAll">Zaakceptuj wszystkie</AppButton>
        <AppButton size="sm" :disabled="saving" data-testid="cookie-save" @click="saveChoices">
          Zapisz wybór
        </AppButton>
      </div>

      <p class="mt-4 text-xs text-muted-foreground">
        Niezbędne ciasteczka działają zawsze. Wybór zapisujemy z datą i wersją polityki, żebyś mógł go później sprawdzić.
        <span v-if="allAccepted" class="font-semibold">Zgadzasz się na wszystkie kategorie.</span>
      </p>
    </section>
  </div>
</template>
