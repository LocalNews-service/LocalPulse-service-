<script setup lang="ts">
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { Heart, LogOut, MessageSquare, Settings, User } from "lucide-vue-next";
import AppDropdown from "@/components/ui/AppDropdown.vue";
import AppButton from "@/components/ui/AppButton.vue";
import { useAuthStore } from "@/stores/auth";
import { getLoginUrl } from "@/lib/auth-redirects";
import pl from "@/i18n/pl";

const auth = useAuthStore();
const route = useRoute();
const router = useRouter();

const panelPath = computed(() => (auth.isEditor ? "/editor" : "/user"));
const initial = computed(() => auth.user?.name?.charAt(0).toUpperCase() ?? "U");

const loginHref = computed(() =>
  getLoginUrl({
    mode: "login",
    redirect: route.path === "/" ? undefined : `${route.path}${route.fullPath.includes("?") ? "" : ""}`,
  }),
);

async function handleLogout(): Promise<void> {
  await auth.logout();
  await router.push(auth.isEditor ? "/login?editor=1" : "/login");
}
</script>

<template>
  <AppButton v-if="!auth.user" :to="loginHref" size="sm">{{ pl.auth.signIn }}</AppButton>

  <AppDropdown v-else>
    <template #trigger>
      <button
        type="button"
        class="inline-flex h-9 w-9 items-center justify-center rounded-full bg-primary/10 text-sm font-bold text-primary"
        aria-label="Menu użytkownika"
        data-testid="user-menu-trigger"
      >
        {{ initial }}
      </button>
    </template>
    <template #content>
      <div class="px-2 py-1.5 text-sm">
        <div class="font-medium">{{ auth.user?.name || pl.cms.guestUser }}</div>
        <div class="text-xs text-muted-foreground">{{ auth.user?.email }}</div>
      </div>
      <div class="-mx-1 my-1 h-px bg-border" />
      <RouterLink :to="panelPath" class="flex items-center rounded-sm px-2 py-1.5 text-sm hover:bg-accent">
        <User class="mr-2 h-4 w-4" />
        {{ auth.isEditor ? pl.cms.editorPanelLabel : pl.cms.panelLabel }}
      </RouterLink>
      <template v-if="!auth.isEditor">
        <RouterLink to="/favorites" class="flex items-center rounded-sm px-2 py-1.5 text-sm hover:bg-accent">
          <Heart class="mr-2 h-4 w-4" />
          Obserwowane ogłoszenia
        </RouterLink>
        <RouterLink to="/messages" class="flex items-center rounded-sm px-2 py-1.5 text-sm hover:bg-accent">
          <MessageSquare class="mr-2 h-4 w-4" />
          Wiadomości ogłoszeń
        </RouterLink>
      </template>
      <RouterLink
        v-if="auth.isEditor"
        to="/editor/settings"
        class="flex items-center rounded-sm px-2 py-1.5 text-sm hover:bg-accent"
      >
        <Settings class="mr-2 h-4 w-4" />
        Ustawienia redaktora
      </RouterLink>
      <div class="-mx-1 my-1 h-px bg-border" />
      <button
        type="button"
        class="flex w-full items-center rounded-sm px-2 py-1.5 text-sm hover:bg-accent"
        data-testid="logout"
        @click="handleLogout"
      >
        <LogOut class="mr-2 h-4 w-4" />
        {{ pl.cms.logout }}
      </button>
    </template>
  </AppDropdown>
</template>
