<script setup lang="ts">
withDefaults(defineProps<{ lines?: number; avatar?: boolean; class?: string }>(), { lines: 3, avatar: false });
</script>

<template>
  <div :class="['animate-pulse', $props.class ?? '']" aria-hidden="true">
    <div v-if="avatar" class="mb-3 h-10 w-10 rounded-full bg-muted" />
    <div class="mb-3 aspect-video w-full rounded-xl bg-muted" />
    <div class="mb-2 h-5 w-3/4 rounded bg-muted" />
    <div v-for="line in lines" :key="line" class="mb-2 h-3 rounded bg-muted" :class="line === lines ? 'w-2/3' : 'w-full'" />
  </div>
</template>
