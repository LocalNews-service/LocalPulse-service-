import { ref } from "vue";
import { defineStore } from "pinia";

export interface ToastMessage {
  id: number;
  title: string;
  description?: string;
  variant: "default" | "success" | "destructive" | "info";
}

let nextId = 1;

export const useToastStore = defineStore("toast", () => {
  const messages = ref<ToastMessage[]>([]);

  function push(toast: Omit<ToastMessage, "id">): number {
    const id = nextId++;
    messages.value = [...messages.value, { ...toast, id }];
    setTimeout(() => dismiss(id), 5000);
    return id;
  }

  function dismiss(id: number): void {
    messages.value = messages.value.filter((message) => message.id !== id);
  }

  const success = (title: string, description?: string) =>
    push({ title, description, variant: "success" });
  const error = (title: string, description?: string) =>
    push({ title, description, variant: "destructive" });
  const info = (title: string, description?: string) => push({ title, description, variant: "info" });
  const notify = (title: string, description?: string) =>
    push({ title, description, variant: "default" });

  return { messages, push, dismiss, success, error, info, notify };
});
