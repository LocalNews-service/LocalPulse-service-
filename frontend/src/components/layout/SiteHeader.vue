<script setup lang="ts">
import { computed, ref } from "vue";
import { useRoute } from "vue-router";
import { ChevronDown, Menu, Radio, Search, X } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import SearchDialog from "@/components/public/SearchDialog.vue";
import UserMenu from "@/components/layout/UserMenu.vue";
import NotificationBell from "@/components/layout/NotificationBell.vue";
import { useAuthStore } from "@/stores/auth";
import pl from "@/i18n/pl";
import BrandMark from "@/components/brand/BrandMark.vue";

const auth = useAuthStore();
const route = useRoute();

const mobileOpen = ref(false);
const searchOpen = ref(false);
const loginMenuOpen = ref(false);

const navItems = computed(() => [
  { path: "/", label: pl.nav.home },
  { path: "/sekcje", label: pl.nav.sections },
  { path: "/categories", label: pl.nav.category },
  { path: "/ads", label: "Ogłoszenia" },
  { path: "/mapa", label: pl.nav.map },
  ...(auth.isAdmin ? [{ path: "/editor", label: pl.nav.admin }] : []),
]);

function isActive(path: string): boolean {
  return route.path === path;
}

function closeMenus(): void {
  mobileOpen.value = false;
  loginMenuOpen.value = false;
}
</script>

<template>
  <header class="public-header sticky top-0 z-50 border-b bg-card/95 backdrop-blur supports-[backdrop-filter]:bg-card/80">
    <div class="public-ticker overflow-hidden text-alert-foreground">
      <div class="container flex items-center gap-2 py-1 text-xs font-semibold">
        <span class="flex shrink-0 items-center gap-1">
          <Radio class="h-3 w-3 animate-pulse-live" />
          {{ pl.hero.live }}
        </span>
        <div class="overflow-hidden whitespace-nowrap">
          <span class="inline-block animate-[slide-in_0.5s_ease-out]">{{ pl.header.breakingTicker }}</span>
        </div>
      </div>
    </div>

    <div class="container flex h-14 items-center justify-between">
      <RouterLink to="/" class="flex items-center gap-2" data-testid="brand-link">
        <BrandMark />
        <span class="text-xl font-black tracking-tight">
          {{ pl.branding.logoPrefix }}<span class="text-primary">{{ pl.branding.logoSuffix }}</span>
        </span>
      </RouterLink>

      <nav class="hidden items-center gap-1 md:flex">
        <AppButton
          v-for="item in navItems"
          :key="item.path"
          :to="item.path"
          size="sm"
          :variant="isActive(item.path) ? 'default' : 'ghost'"
          class="text-sm font-medium"
        >
          {{ item.label }}
        </AppButton>
      </nav>

      <div class="flex items-center gap-2">
        <AppButton
          variant="ghost"
          size="icon"
          class="h-9 w-9"
          :aria-label="pl.search.title"
          data-testid="search-open"
          @click="searchOpen = true"
        >
          <Search class="h-4 w-4" />
        </AppButton>

        <template v-if="auth.isAuthenticated">
          <NotificationBell />
          <UserMenu />
        </template>

        <div v-else class="relative hidden md:block">
          <AppButton variant="outline" class="flex items-center gap-2" @click="loginMenuOpen = !loginMenuOpen">
            {{ pl.auth.signIn }}
            <ChevronDown class="h-4 w-4" />
          </AppButton>
          <div
            v-if="loginMenuOpen"
            class="absolute right-0 mt-2 w-64 rounded-md border bg-popover p-1 text-popover-foreground shadow-md"
          >
            <RouterLink
              to="/login"
              class="block rounded-sm px-2 py-1.5 text-sm hover:bg-accent"
              @click="closeMenus"
            >
              {{ pl.auth.userLogin }}
            </RouterLink>
            <RouterLink
              to="/login?mode=register"
              class="block rounded-sm px-2 py-1.5 text-sm hover:bg-accent"
              @click="closeMenus"
            >
              {{ pl.auth.userRegister }}
            </RouterLink>
          </div>
        </div>

        <AppButton
          variant="ghost"
          size="icon"
          class="h-9 w-9 md:hidden"
          :aria-label="pl.header.menu"
          @click="mobileOpen = !mobileOpen"
        >
          <X v-if="mobileOpen" class="h-4 w-4" />
          <Menu v-else class="h-4 w-4" />
        </AppButton>
      </div>
    </div>

    <nav v-if="mobileOpen" class="animate-slide-in border-t bg-card md:hidden">
      <div class="container flex flex-col gap-1 py-2">
        <AppButton
          v-for="item in navItems"
          :key="item.path"
          :to="item.path"
          block
          class="justify-start"
          :variant="isActive(item.path) ? 'default' : 'ghost'"
          @click="closeMenus"
        >
          {{ item.label }}
        </AppButton>

        <div v-if="!auth.isAuthenticated" class="mt-2 border-t pt-2">
          <AppButton to="/login" block variant="ghost" class="justify-start" @click="closeMenus">
            {{ pl.auth.userLogin }}
          </AppButton>
          <AppButton to="/login?mode=register" block variant="ghost" class="justify-start" @click="closeMenus">
            {{ pl.auth.userRegister }}
          </AppButton>
        </div>
      </div>
    </nav>
  </header>

  <SearchDialog v-model:open="searchOpen" />
</template>
