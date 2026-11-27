<script setup lang="ts">
import { computed, ref } from "vue";
import { useMutation, useQuery } from "@tanstack/vue-query";
import { Heart, Loader2, MessageSquare, Send, ThumbsDown, ThumbsUp } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import { commentMarketplaceAd, fetchMarketplaceCommunity, reactMarketplaceAd } from "@/api/marketplace.api";
import { commentPost, fetchPostCommunity, reactToPost } from "@/api/community.api";
import { getLoginUrl } from "@/lib/auth-redirects";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";
import type { ContentReactionSummary } from "@/types";

const props = withDefaults(
  defineProps<{
    target: "post" | "ad";
    slug: string;
    loginRedirect?: string;
    title?: string;
  }>(),
  { title: "Komentarze", loginRedirect: undefined },
);

const auth = useAuthStore();
const toast = useToastStore();
const draft = ref("");

const queryKey = computed(() => ["community", props.target, props.slug]);

const communityQuery = useQuery({
  queryKey,
  queryFn: () =>
    props.target === "post"
      ? fetchPostCommunity(props.slug, auth.token)
      : fetchMarketplaceCommunity(props.slug, auth.token),
  staleTime: 30_000,
});

const reactions = computed<ContentReactionSummary | null>(
  () => communityQuery.data.value?.reactions ?? null,
);
const comments = computed(() => communityQuery.data.value?.comments ?? []);

const reactionOptions = computed(() => {
  const tally = reactions.value;
  return [
    { type: "LIKE", label: "Lubię", icon: ThumbsUp, count: tally?.like ?? 0 },
    { type: "LOVE", label: "Super", icon: Heart, count: tally?.love ?? 0 },
    { type: "SAD", label: "Smutne", icon: MessageSquare, count: tally?.sad ?? 0 },
    { type: "ANGRY", label: "Złe", icon: ThumbsDown, count: tally?.angry ?? 0 },
  ];
});

const react = useMutation({
  mutationFn: (type: string) => {
    if (!auth.token) throw new Error("Zaloguj się, aby zareagować.");
    return props.target === "post"
      ? reactToPost(auth.token, props.slug, type)
      : reactMarketplaceAd(auth.token, props.slug, type);
  },
  onSuccess: () => void communityQuery.refetch(),
  onError: (error: Error) => toast.error(error.message),
});

const comment = useMutation({
  mutationFn: (content: string) => {
    if (!auth.token) throw new Error("Zaloguj się, aby komentować.");
    return props.target === "post"
      ? commentPost(auth.token, props.slug, content)
      : commentMarketplaceAd(auth.token, props.slug, content);
  },
  onSuccess: () => {
    draft.value = "";
    void communityQuery.refetch();
  },
  onError: (error: Error) => toast.error(error.message),
});

const loginHref = computed(
  () => getLoginUrl({ mode: "login", redirect: props.loginRedirect ?? undefined }),
);

function submit(): void {
  const content = draft.value.trim();
  if (!content) return;
  comment.mutate(content);
}

function formatDate(value: string): string {
  return new Date(value).toLocaleString("pl-PL", {
    day: "numeric",
    month: "long",
    hour: "2-digit",
    minute: "2-digit",
  });
}
</script>

<template>
  <section
    class="space-y-4 rounded-3xl border bg-card p-6 shadow-sm"
    :data-testid="`community-${target}`"
  >
    <header class="flex flex-wrap items-center justify-between gap-3">
      <h2 class="text-lg font-black">
        {{ title }} ({{ comments.length }})
      </h2>
      <div v-if="reactions?.enabled" class="flex flex-wrap items-center gap-1.5">
        <button
          v-for="option in reactionOptions"
          :key="option.type"
          type="button"
          class="inline-flex items-center gap-1.5 rounded-full border px-3 py-1.5 text-xs font-semibold transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          :class="
            reactions?.mine === option.type
              ? 'border-primary bg-primary/10 text-primary'
              : 'border-input text-muted-foreground hover:bg-accent'
          "
          :aria-label="`${option.label}: ${option.count}`"
          :aria-pressed="reactions?.mine === option.type"
          :disabled="react.isPending.value"
          @click="auth.isAuthenticated ? react.mutate(option.type) : undefined"
        >
          <component :is="option.icon" class="h-3.5 w-3.5" aria-hidden="true" />
          <span>{{ option.count }}</span>
        </button>
      </div>
    </header>

    <form v-if="auth.isAuthenticated" class="flex gap-2" @submit.prevent="submit">
      <label class="sr-only" for="community-comment">Treść komentarza</label>
      <input
        id="community-comment"
        v-model="draft"
        maxlength="2000"
        class="flex h-10 w-full rounded-xl border border-input bg-background px-3 text-sm"
        placeholder="Napisz komentarz…"
        :data-testid="`community-input-${target}`"
      />
      <AppButton type="submit" :disabled="comment.isPending.value || !draft.trim()">
        <Loader2 v-if="comment.isPending.value" class="h-4 w-4 animate-spin" aria-hidden="true" />
        <Send v-else class="h-4 w-4" aria-hidden="true" />
        Dodaj
      </AppButton>
    </form>
    <p v-else class="text-sm text-muted-foreground">
      <RouterLink :to="loginHref" class="font-semibold text-primary">Zaloguj się</RouterLink>, aby
      komentować i reagować.
    </p>

    <p v-if="communityQuery.isLoading.value" class="text-sm text-muted-foreground">
      Wczytywanie komentarzy…
    </p>
    <p v-else-if="!comments.length" class="text-sm text-muted-foreground">
      Brak komentarzy. Bądź pierwszy.
    </p>
    <ul v-else class="space-y-3">
      <li v-for="item in comments" :key="item.id" class="rounded-2xl bg-muted/60 p-3 text-sm">
        <div class="mb-1 flex items-center justify-between text-xs font-semibold text-muted-foreground">
          <span>{{ item.user?.name ?? "Użytkownik" }}</span>
          <time :datetime="item.createdAt">{{ formatDate(item.createdAt) }}</time>
        </div>
        {{ item.content }}
      </li>
    </ul>
  </section>
</template>
