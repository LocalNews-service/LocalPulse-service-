<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { Inbox, MessageSquare, Send } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import { fetchMarketplaceMessages, sendMarketplaceMessage } from "@/api/marketplace.api";
import { useConversationsStore } from "@/stores/conversations";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";
import { useSeo } from "@/composables/useSeo";

const route = useRoute();
const router = useRouter();
const auth = useAuthStore();
const toast = useToastStore();
const queryClient = useQueryClient();
const conversations = useConversationsStore();

useSeo({
  title: "Wiadomości",
  description: "Rozmowy dotyczące ogłoszeń lokalnych.",
  url: "/messages",
});

// A thread is addressed as /messages/{userId}; the older ?user= form is still
// accepted so links sent before the change keep working.
const activeUserId = computed(() => {
  const fromPath = route.params.userId;
  if (typeof fromPath === "string") return fromPath;
  const fromQuery = route.query.user;
  return typeof fromQuery === "string" ? fromQuery : "";
});

const draft = ref("");

const listQuery = useQuery({
  queryKey: ["marketplace", "conversations"],
  queryFn: () => conversations.load(true).then(() => conversations.items),
  staleTime: 15_000,
});

const messagesQuery = useQuery({
  queryKey: computed(() => ["marketplace", "messages", activeUserId.value]),
  queryFn: () => fetchMarketplaceMessages(auth.token as string, activeUserId.value),
  enabled: computed(() => Boolean(activeUserId.value && auth.token)),
  refetchInterval: 15_000,
});

const activeConversation = computed(() =>
  (listQuery.data.value ?? []).find((item) => item.userId === activeUserId.value),
);

const sendMutation = useMutation({
  mutationFn: (text: string) =>
    sendMarketplaceMessage(auth.token as string, {
      receiverId: activeUserId.value,
      adId: activeConversation.value?.ad?.id,
      message: text,
    }),
  onSuccess: () => {
    draft.value = "";
    void queryClient.invalidateQueries({ queryKey: ["marketplace", "messages", activeUserId.value] });
    void queryClient.invalidateQueries({ queryKey: ["marketplace", "conversations"] });
  },
  onError: (error: Error) => toast.error(error.message),
});

watch(
  () => activeUserId.value,
  (value) => {
    if (!value) draft.value = "";
  },
);

function open(userId: string): void {
  void router.replace(`/messages/${encodeURIComponent(userId)}`);
}

function send(): void {
  const text = draft.value.trim();
  if (!text || !activeUserId.value) return;
  sendMutation.mutate(text);
}

function formatDate(value: string): string {
  return new Date(value).toLocaleString("pl-PL", {
    day: "numeric",
    month: "short",
    hour: "2-digit",
    minute: "2-digit",
  });
}

function isMine(senderId: string | undefined): boolean {
  return senderId === auth.user?.id;
}
</script>

<template>
  <div class="container py-8">
    <div class="mb-6">
      <h1 class="text-3xl font-black md:text-4xl">Wiadomości ogłoszeń</h1>
      <p class="mt-2 text-muted-foreground">Rozmowy ze sprzedającymi i kupującymi.</p>
    </div>

    <div class="grid gap-6 lg:grid-cols-[320px_1fr]">
      <aside class="rounded-3xl border bg-card p-2 shadow-sm">
        <p v-if="listQuery.isLoading.value" class="p-4 text-sm text-muted-foreground">Ładowanie…</p>
        <p v-else-if="!listQuery.data.value?.length" class="p-4 text-sm text-muted-foreground">
          Nie masz jeszcze żadnych rozmów.
        </p>
        <ul v-else class="max-h-[70vh] space-y-1 overflow-y-auto">
          <li v-for="item in listQuery.data.value" :key="item.userId">
            <button
              type="button"
              class="flex w-full items-start gap-3 rounded-2xl p-3 text-left transition hover:bg-muted"
              :class="item.userId === activeUserId && 'bg-muted'"
              @click="open(item.userId)"
            >
              <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-primary/10 font-bold text-primary">
                {{ item.user?.name?.charAt(0) ?? "U" }}
              </div>
              <div class="min-w-0 flex-1">
                <div class="flex items-center justify-between gap-2">
                  <span class="truncate font-bold">{{ item.user?.name ?? "Użytkownik" }}</span>
                  <span
                    v-if="item.unreadCount > 0"
                    class="rounded-full bg-primary px-2 text-[10px] font-bold text-primary-foreground"
                  >
                    {{ item.unreadCount }}
                  </span>
                </div>
                <p class="truncate text-xs text-muted-foreground">{{ item.lastMessage }}</p>
                <p v-if="item.ad" class="truncate text-[11px] text-muted-foreground">Dot.: {{ item.ad.title }}</p>
              </div>
            </button>
          </li>
        </ul>
      </aside>

      <section class="flex min-h-[60vh] flex-col rounded-3xl border bg-card shadow-sm">
        <template v-if="activeUserId">
          <header class="flex items-center gap-3 border-b p-4">
            <MessageSquare class="h-5 w-5 text-primary" />
            <div>
              <div class="font-bold">{{ activeConversation?.user?.name ?? "Rozmowa" }}</div>
              <div v-if="activeConversation?.ad" class="text-xs text-muted-foreground">
                Ogłoszenie: {{ activeConversation.ad.title }}
              </div>
            </div>
          </header>

          <div class="flex-1 space-y-3 overflow-y-auto p-4">
            <p v-if="messagesQuery.isLoading.value" class="text-sm text-muted-foreground">Ładowanie…</p>
            <p v-else-if="!messagesQuery.data.value?.length" class="text-sm text-muted-foreground">
              Brak wiadomości. Napisz pierwszą.
            </p>
            <div
              v-for="message in messagesQuery.data.value"
              :key="message.id"
              class="flex"
              :class="isMine(message.sender?.id) ? 'justify-end' : 'justify-start'"
            >
              <div
                class="max-w-[75%] rounded-2xl px-4 py-2 text-sm"
                :class="isMine(message.sender?.id) ? 'bg-primary text-primary-foreground' : 'bg-muted'"
              >
                <p class="whitespace-pre-line">{{ message.message }}</p>
                <p class="mt-1 text-[10px] opacity-70">{{ formatDate(message.createdAt) }}</p>
              </div>
            </div>
          </div>

          <form class="flex gap-2 border-t p-4" @submit.prevent="send">
            <input
              v-model="draft"
              class="flex h-10 w-full rounded-xl border border-input bg-background px-3 text-sm"
              placeholder="Napisz wiadomość…"
              data-testid="message-input"
            />
            <AppButton type="submit" :disabled="sendMutation.isPending.value">
              <Send class="h-4 w-4" /> Wyślij
            </AppButton>
          </form>
        </template>

        <div v-else class="flex flex-1 flex-col items-center justify-center gap-2 p-8 text-center">
          <Inbox class="h-10 w-10 text-muted-foreground" />
          <p class="font-bold">Wybierz rozmowę</p>
          <p class="text-sm text-muted-foreground">Albo wejdź w ogłoszenie i napisz do sprzedającego.</p>
          <AppButton variant="outline" to="/ads">Przejdź do ogłoszeń</AppButton>
        </div>
      </section>
    </div>
  </div>
</template>
