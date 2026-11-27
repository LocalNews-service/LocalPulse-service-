import { ref } from "vue";
import { request } from "@/api/client";

export type PushState = "unsupported" | "default" | "granted" | "denied" | "busy";

const state = ref<PushState>("default");
const error = ref("");

function base64ToBytes(value: string): Uint8Array<ArrayBuffer> {
  const padded = (value + "=".repeat((4 - (value.length % 4)) % 4)).replace(/-/g, "+").replace(/_/g, "/");
  const raw = atob(padded);
  const bytes = new Uint8Array(new ArrayBuffer(raw.length));
  for (let index = 0; index < raw.length; index += 1) bytes[index] = raw.charCodeAt(index);
  return bytes;
}

export function usePush() {
  const supported = typeof window !== "undefined" && "serviceWorker" in navigator && "PushManager" in window;

  async function register(): Promise<void> {
    if (!supported) {
      state.value = "unsupported";
      return;
    }

    await navigator.serviceWorker.register("/push-sw.js");
    const registration = await navigator.serviceWorker.ready;
    const existing = await registration.pushManager.getSubscription();
    state.value = existing ? "granted" : Notification.permission === "denied" ? "denied" : "default";
  }

  // enable asks for permission and stores the subscription with the reader's
  // area, so only events near them arrive.
  async function enable(token: string, area?: { lat: number; lng: number; radiusKm: number }): Promise<boolean> {
    if (!supported) {
      state.value = "unsupported";
      return false;
    }

    state.value = "busy";
    error.value = "";
    try {
      const permission = await Notification.requestPermission();
      if (permission !== "granted") {
        state.value = permission === "denied" ? "denied" : "default";
        return false;
      }

      await navigator.serviceWorker.register("/push-sw.js");
      const registration = await navigator.serviceWorker.ready;
      const subscription =
        (await registration.pushManager.getSubscription()) ??
        (await registration.pushManager.subscribe({
          userVisibleOnly: true,
          applicationServerKey: base64ToBytes(import.meta.env.VITE_WEBPUSH_PUBLIC_KEY ?? ""),
        }));

      const json = subscription.toJSON() as { endpoint?: string; keys?: { p256dh?: string; auth?: string } };
      await request<void>("/push/subscribe", {
        method: "POST",
        token,
        body: {
          endpoint: json.endpoint,
          keys: { p256dh: json.keys?.p256dh, auth: json.keys?.auth },
          lat: area?.lat,
          lng: area?.lng,
          radiusKm: area?.radiusKm ?? 15,
        },
      });

      state.value = "granted";
      return true;
    } catch (cause) {
      state.value = "default";
      error.value = cause instanceof Error ? cause.message : "Nie udało się włączyć powiadomień";
      return false;
    }
  }

  async function disable(token: string): Promise<void> {
    if (!supported) return;
    const registration = await navigator.serviceWorker.ready;
    const subscription = await registration.pushManager.getSubscription();
    if (!subscription) return;

    await request<void>("/push/unsubscribe", {
      method: "POST",
      token,
      body: { endpoint: subscription.endpoint },
    }).catch(() => undefined);
    await subscription.unsubscribe();
    state.value = "default";
  }

  return { state, error, supported, register, enable, disable };
}
