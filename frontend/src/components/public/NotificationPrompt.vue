<script setup lang="ts">
import { computed, ref } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { Bell } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import { fetchNotificationConfig } from "@/api/portal.api";

const DEFAULT_IMAGE = "https://onesignal.com/assets/common/permission-dialog-chrome.png";

const open = ref(false);

const { data: config } = useQuery({
  queryKey: ["notification-config"],
  queryFn: fetchNotificationConfig,
  staleTime: 60_000,
  retry: 0,
});

const title = computed(() => config.value?.title ?? "Odblokuj powiadomienia");
const subtitle = computed(
  () => config.value?.subtitle ?? "Wykonaj te instrukcje, aby zezwolić na powiadomienia",
);
const imageUrl = computed(() => config.value?.instructionImageUrl ?? DEFAULT_IMAGE);

async function requestPermission(): Promise<void> {
  if (!("Notification" in window)) {
    open.value = true;
    return;
  }
  if (Notification.permission === "granted") return;
  if (Notification.permission === "denied") {
    open.value = true;
    return;
  }
  const permission: NotificationPermission = await Notification.requestPermission();
  if (permission === "denied") open.value = true;
}
</script>

<template>
  <div v-if="config === undefined || config.fabEnabled">
    <button
      type="button"
      class="fixed bottom-6 right-6 z-40 flex h-14 w-14 items-center justify-center rounded-full bg-primary text-primary-foreground shadow-lg transition-colors hover:bg-primary/90"
      :aria-label="title"
      @click="requestPermission"
    >
      <Bell class="h-6 w-6" />
    </button>

    <Teleport to="body">
      <div v-if="open" class="fixed inset-0 z-[100] flex items-center justify-center bg-black/50 p-4" @click.self="open = false">
        <div class="w-full max-w-lg rounded-lg border bg-background p-6 shadow-lg">
          <h2 class="text-lg font-semibold">{{ title }}</h2>
          <p class="mt-1 text-sm text-muted-foreground">{{ subtitle }}</p>

          <div class="mt-4 overflow-hidden rounded-lg border bg-muted">
            <img :src="imageUrl" alt="Instrukcja odblokowania powiadomień w przeglądarce" class="h-auto w-full" />
          </div>

          <p class="mt-3 text-xs text-muted-foreground">
            Kliknij ikonę kłódki w pasku adresu, przejdź do Uprawnień i ustaw Powiadomienia na Zezwól.
          </p>

          <div class="mt-4 flex justify-end gap-2">
            <AppButton variant="outline" @click="open = false">Zamknij</AppButton>
            <AppButton @click="requestPermission">Spróbuj ponownie</AppButton>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>
