<script setup lang="ts">
import { PlusCircle } from "lucide-vue-next";
import CmsSidebar from "@/components/cms/CmsSidebar.vue";
import ChatBot from "@/components/cms/ChatBot.vue";
import { userModules } from "@/composables/useCmsModules";
import pl from "@/i18n/pl";
</script>

<template>
  <div class="cms-panel min-h-screen bg-background">
    <div class="mx-auto flex min-h-screen max-w-[1600px] flex-col lg:flex-row">
      <CmsSidebar :modules="userModules" base-path="/user" :brand="{ title: 'Panorama', subtitle: 'Kraju', icon: PlusCircle }" />
      <main class="flex-1 px-4 py-8 md:px-10">
        <p class="mb-4 text-xs font-semibold uppercase tracking-widest text-muted-foreground">{{ pl.cms.panelLabel }}</p>
        <RouterView />
      </main>
    </div>
    <ChatBot />
  </div>
</template>
