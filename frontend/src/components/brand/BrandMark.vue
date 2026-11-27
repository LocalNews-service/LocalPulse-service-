<script setup lang="ts">
withDefaults(defineProps<{ size?: "sm" | "md" | "lg"; tone?: "default" | "light" }>(), {
  size: "md",
  tone: "default",
});
</script>

<template>
  <img
    src="/logo.png"
    :alt="tone === 'light' ? '' : 'Panorama Kraju'"
    :class="[
      'shrink-0 rounded-lg object-contain',
      size === 'sm' ? 'h-8 w-8' : size === 'lg' ? 'h-12 w-12' : 'h-10 w-10',
      tone === 'light' ? 'bg-white/95 p-0.5' : '',
    ]"
  />
</template>
