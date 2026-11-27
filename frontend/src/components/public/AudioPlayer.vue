<script setup lang="ts">
import { onMounted, ref } from "vue";
import { Headphones, Loader2, Play, Pause } from "lucide-vue-next";

export interface AudioTrack {
  id: string;
  title: string;
  description?: string;
  src: string;
  duration?: string;
}

const props = defineProps<{ track: AudioTrack; title?: string }>();

const audio = ref<HTMLAudioElement | null>(null);
const playing = ref(false);
const loading = ref(false);
const progress = ref(0);
const error = ref(false);

function toggle(): void {
  const element = audio.value;
  if (!element) return;
  if (playing.value) {
    element.pause();
    return;
  }
  loading.value = true;
  void element
    .play()
    .catch(() => {
      error.value = true;
    })
    .finally(() => {
      loading.value = false;
    });
}

function onTimeUpdate(): void {
  const element = audio.value;
  if (!element || !element.duration) return;
  progress.value = Math.round((element.currentTime / element.duration) * 100);
}

function seek(event: MouseEvent): void {
  const element = audio.value;
  if (!element || !element.duration) return;
  const bar = event.currentTarget as HTMLElement;
  const ratio = (event.clientX - bar.getBoundingClientRect().left) / bar.offsetWidth;
  element.currentTime = Math.min(Math.max(ratio, 0), 1) * element.duration;
}

onMounted(() => {
  progress.value = 0;
});
</script>

<template>
  <section class="rounded-3xl border bg-card p-5 shadow-sm" data-testid="audio-player">
    <p class="flex items-center gap-2 text-xs font-black uppercase tracking-wide text-muted-foreground">
      <Headphones class="h-4 w-4" aria-hidden="true" />
      {{ title ?? "Do posłuchania" }}
    </p>

    <div class="mt-3 flex items-center gap-3">
      <button
        type="button"
        class="grid h-12 w-12 shrink-0 place-items-center rounded-full bg-primary text-primary-foreground transition-transform hover:scale-105"
        :aria-label="playing ? 'Zatrzymaj' : 'Odtwórz'"
        @click="toggle"
      >
        <Loader2 v-if="loading" class="h-5 w-5 animate-spin" aria-hidden="true" />
        <Pause v-else-if="playing" class="h-5 w-5" aria-hidden="true" />
        <Play v-else class="h-5 w-5" aria-hidden="true" />
      </button>

      <div class="min-w-0 flex-1">
        <p class="truncate text-sm font-bold">{{ props.track.title }}</p>
        <p v-if="props.track.description" class="truncate text-xs text-muted-foreground">
          {{ props.track.description }}
        </p>
        <div
          class="mt-2 h-1.5 w-full cursor-pointer rounded-full bg-muted"
          role="slider"
          :aria-valuenow="progress"
          aria-valuemin="0"
          aria-valuemax="100"
          aria-label="Postęp odtwarzania"
          tabindex="0"
          @click="seek"
        >
          <div class="h-full rounded-full bg-primary transition-[width]" :style="{ width: `${progress}%` }" />
        </div>
      </div>

      <span v-if="props.track.duration" class="shrink-0 text-xs font-semibold text-muted-foreground">
        {{ props.track.duration }}
      </span>
    </div>

    <p v-if="error" class="mt-2 text-xs text-alert">Nie udało się odtworzyć nagrania. Spróbuj ponownie.</p>

    <audio
      ref="audio"
      :src="props.track.src"
      preload="none"
      @play="playing = true"
      @pause="playing = false"
      @ended="playing = false"
      @timeupdate="onTimeUpdate"
    />
  </section>
</template>
