<script setup lang="ts">
import { computed, ref } from "vue";
import { Check, Link as LinkIcon, Share2 } from "lucide-vue-next";
import AppDropdown from "@/components/ui/AppDropdown.vue";
import pl from "@/i18n/pl";

const props = defineProps<{ url: string; title: string; description?: string }>();

const copied = ref(false);

const fullUrl = computed(() =>
  props.url.startsWith("http") ? props.url : `${window.location.origin}${props.url}`,
);

const shareLinks = computed(() => {
  const encodedUrl = encodeURIComponent(fullUrl.value);
  const encodedTitle = encodeURIComponent(props.title);
  return [
    { label: pl.share.facebook, href: `https://www.facebook.com/sharer/sharer.php?u=${encodedUrl}` },
    { label: pl.share.twitter, href: `https://twitter.com/intent/tweet?url=${encodedUrl}&text=${encodedTitle}` },
    { label: pl.share.linkedin, href: `https://www.linkedin.com/sharing/share-offsite/?url=${encodedUrl}` },
    { label: pl.share.whatsapp, href: `https://wa.me/?text=${encodedTitle}%20${encodedUrl}` },
  ];
});

async function copyLink(): Promise<void> {
  try {
    await navigator.clipboard.writeText(fullUrl.value);
    copied.value = true;
    setTimeout(() => {
      copied.value = false;
    }, 2000);
  } catch {
    copied.value = false;
  }
}
</script>

<template>
  <AppDropdown align="start" panel-class="w-48">
    <template #trigger>
      <button
        type="button"
        class="inline-flex h-9 items-center gap-1.5 rounded-md border border-input bg-background px-3 text-sm font-medium hover:bg-accent"
      >
        <Share2 class="h-4 w-4" />
        {{ pl.share.title }}
      </button>
    </template>
    <template #content>
      <a
        v-for="link in shareLinks"
        :key="link.label"
        :href="link.href"
        target="_blank"
        rel="noopener noreferrer"
        class="block cursor-pointer rounded-sm px-2 py-1.5 text-sm hover:bg-accent"
      >
        {{ link.label }}
      </a>
      <button type="button" class="flex w-full cursor-pointer items-center gap-2 rounded-sm px-2 py-1.5 text-sm hover:bg-accent" @click="copyLink">
        <Check v-if="copied" class="h-4 w-4" />
        <LinkIcon v-else class="h-4 w-4" />
        {{ copied ? pl.share.copied : pl.share.copyLink }}
      </button>
    </template>
  </AppDropdown>
</template>
