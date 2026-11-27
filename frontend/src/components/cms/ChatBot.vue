<script setup lang="ts">
import { nextTick, ref, watch } from "vue";
import { Bot, Loader2, Minimize2, Send } from "lucide-vue-next";
import { askChatbot } from "@/api/chatbot.api";
import { cn } from "@/lib/utils";

interface ChatMessage {
  role: "user" | "bot";
  content: string;
}

const GREETING =
  "Cześć! Jestem asystentem AktualnościSubmitter. Pomogę Ci w panelu CMS: nowe zgłoszenia, mapa, statusy i historia. O co chodzi?";
const FALLBACK = "Przepraszam, nie udało się uzyskać odpowiedzi. Sprawdź połączenie lub uruchom serwer API.";

const messages = ref<ChatMessage[]>([{ role: "bot", content: GREETING }]);
const input = ref("");
const isLoading = ref(false);
const isOpen = ref(false);
const scrollRef = ref<HTMLElement | null>(null);

async function scrollToBottom(): Promise<void> {
  await nextTick();
  if (scrollRef.value) scrollRef.value.scrollTop = scrollRef.value.scrollHeight;
}

watch([messages, isLoading], () => void scrollToBottom(), { deep: true });

async function handleSend(): Promise<void> {
  const question = input.value.trim();
  if (!question || isLoading.value) return;

  input.value = "";
  messages.value.push({ role: "user", content: question });
  isLoading.value = true;

  try {
    const answer = await askChatbot(question);
    messages.value.push({ role: "bot", content: answer.answer ?? "Brak odpowiedzi." });
  } catch {
    messages.value.push({ role: "bot", content: FALLBACK });
  } finally {
    isLoading.value = false;
  }
}
</script>

<template>
  <button
    v-if="!isOpen"
    type="button"
    class="fixed bottom-6 right-6 z-50 flex h-14 w-14 items-center justify-center rounded-full bg-primary text-primary-foreground shadow-2xl hover:bg-primary/90"
    aria-label="Otwórz asystenta AI"
    data-testid="chatbot-open"
    @click="isOpen = true"
  >
    <Bot class="h-6 w-6" />
  </button>

  <div
    v-else
    :class="
      cn(
        'fixed bottom-6 right-6 z-50 flex h-[550px] w-[350px] flex-col overflow-hidden rounded-[2rem] border-none bg-card shadow-2xl md:w-[400px]',
      )
    "
  >
    <div class="flex items-center justify-between border-b bg-muted/50/50 p-5">
      <div class="flex items-center gap-3">
        <div class="shrink-0 rounded-xl bg-primary p-2">
          <Bot class="h-5 w-5 text-primary-foreground" />
        </div>
        <div>
          <p class="text-sm font-black">Asystent AI</p>
          <p class="flex items-center gap-1 text-[10px] font-bold uppercase tracking-wider text-emerald-500">
            <span class="h-1.5 w-1.5 animate-pulse rounded-full bg-success" /> Online
          </p>
        </div>
      </div>
      <button
        type="button"
        class="flex h-8 w-8 items-center justify-center rounded-full hover:bg-accent"
        aria-label="Zamknij asystenta"
        @click="isOpen = false"
      >
        <Minimize2 class="h-4 w-4" />
      </button>
    </div>

    <div ref="scrollRef" class="min-h-0 flex-1 space-y-4 overflow-y-auto p-4">
      <div
        v-for="(message, index) in messages"
        :key="index"
        :class="cn('flex', message.role === 'user' ? 'justify-end' : 'justify-start')"
      >
        <div
          :class="
            cn(
              'max-w-[85%] rounded-2xl px-4 py-2.5 text-sm leading-relaxed',
              message.role === 'user' ? 'bg-primary text-primary-foreground' : 'bg-muted text-foreground',
            )
          "
        >
          {{ message.content }}
        </div>
      </div>
      <div v-if="isLoading" class="flex justify-start">
        <div class="flex items-center gap-2 rounded-2xl bg-muted px-4 py-2.5 text-sm text-muted-foreground">
          <Loader2 class="h-4 w-4 animate-spin" /> Pisze…
        </div>
      </div>
    </div>

    <form class="flex gap-2 border-t p-3" @submit.prevent="handleSend">
      <input
        v-model="input"
        type="text"
        placeholder="Napisz pytanie…"
        class="h-10 flex-1 rounded-xl border border-input bg-background px-3 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        data-testid="chatbot-input"
      />
      <button
        type="submit"
        :disabled="isLoading || !input.trim()"
        class="flex h-10 w-10 items-center justify-center rounded-xl bg-primary text-primary-foreground disabled:opacity-40"
        aria-label="Wyślij"
      >
        <Send class="h-4 w-4" />
      </button>
    </form>
  </div>
</template>
