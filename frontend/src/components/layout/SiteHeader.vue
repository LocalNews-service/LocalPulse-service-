<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useRoute } from "vue-router";
import { ChevronDown, Menu, Newspaper, Radio, Search, X } from "lucide-vue-next";
import AppButton from "@/components/ui/AppButton.vue";
import SearchDialog from "@/components/public/SearchDialog.vue";
import UserMenu from "@/components/layout/UserMenu.vue";
import NotificationBell from "@/components/layout/NotificationBell.vue";
import ThemeToggle from "@/components/layout/ThemeToggle.vue";
import { useAuthStore } from "@/stores/auth";
import pl from "@/i18n/pl";
import BrandMark from "@/components/brand/BrandMark.vue";

const auth = useAuthStore();
const route = useRoute();

const mobileOpen = ref(false);
const searchOpen = ref(false);
const loginMenuOpen = ref(false);
const compact = ref(false);
const moreOpen = ref(false);

// Seven items at most; everything else lives under "Więcej".
const navItems = computed(() => [
  { path: "/", label: "Wiadomości" },
  { path: "/ads", label: "Ogłoszenia" },
  { path: "/katalog-firm", label: "Firmy" },
  { path: "/wydarzenia", label: "Wydarzenia" },
  { path: "/mapa", label: "Mapa" },
  { path: "/wideo", label: "Wideo" },
  ...(auth.isAdmin ? [{ path: "/editor", label: pl.nav.admin }] : []),
]);

const moreItems = computed(() => [
  { path: "/programy", label: "Programy" },
  { path: "/dla-ciebie", label: "Dla Ciebie" },
  { path: "/sekcje", label: "Wszystkie sekcje" },
  { path: "/o-nas", label: "O nas" },
  { path: "/kontakt", label: "Kontakt" },
]);

function onScroll(): void {
  compact.value = window.scrollY > 48;
}

function isActive(path: string): boolean {
  if (path === "/") return route.path === "/" || route.path.startsWith("/artykuly") || route.path.startsWith("/kategoria");
  return route.path === path || route.path.startsWith(`${path}/`);
}

function onShortcut(event: KeyboardEvent): void {
  const target = event.target as HTMLElement | null;
  const typing = target?.tagName === "INPUT" || target?.tagName === "TEXTAREA" || target?.isContentEditable;
  if (event.key === "/" && !typing) {
    event.preventDefault();
    searchOpen.value = true;
  }
}

onMounted(() => {
  window.addEventListener("keydown", onShortcut);
  window.addEventListener("scroll", onScroll, { passive: true });
  onScroll();
});
onBeforeUnmount(() => {
  window.removeEventListener("keydown", onShortcut);
  window.removeEventListener("scroll", onScroll);
});

function closeMenus(): void {
  mobileOpen.value = false;
  loginMenuOpen.value = false;
  moreOpen.value = false;
}
</script>

<template>
  <header class="public-header sticky top-0 z-[1100] border-b bg-card/95 backdrop-blur supports-[backdrop-filter]:bg-card/80">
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

    <div
      class="container flex items-center justify-between transition-[height] duration-200"
      :class="compact ? 'h-12' : 'h-[60px]'"
      data-testid="site-header-bar"
    >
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

        <div class="relative">
          <AppButton
            size="sm"
            variant="ghost"
            class="text-sm font-medium"
            :aria-expanded="moreOpen"
            aria-haspopup="true"
            @click="moreOpen = !moreOpen"
          >
            Więcej
            <ChevronDown class="h-4 w-4" />
          </AppButton>
          <div
            v-if="moreOpen"
            class="absolute right-0 z-[1200] mt-2 w-52 rounded-xl border bg-popover p-1 text-popover-foreground shadow-md"
          >
            <RouterLink
              v-for="item in moreItems"
              :key="item.path"
              :to="item.path"
              class="block rounded-lg px-3 py-2 text-sm hover:bg-accent"
              @click="closeMenus"
            >
              {{ item.label }}
            </RouterLink>
          </div>
        </div>
      </nav>

      <div class="flex items-center gap-2">
        <button
          type="button"
          class="hidden h-9 w-56 items-center gap-2 rounded-xl border bg-background px-3 text-sm text-muted-foreground transition-colors hover:border-primary/40 hover:text-foreground lg:flex"
          :aria-label="pl.search.title"
          data-testid="search-open-desktop"
          @click="searchOpen = true"
        >
          <Search class="h-4 w-4" />
          <span class="flex-1 text-left">Szukaj w serwisie…</span>
          <kbd class="rounded border bg-muted px-1.5 py-0.5 text-[10px] font-semibold">/</kbd>
        </button>

        <AppButton
          variant="ghost"
          size="icon"
          class="h-9 w-9 lg:hidden"
          :aria-label="pl.search.title"
          data-testid="search-open"
          @click="searchOpen = true"
        >
          <Search class="h-4 w-4" />
        </AppButton>

        <ThemeToggle class="hidden sm:inline-flex" />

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
            <div class="-mx-1 my-1 h-px bg-border" />
            <p class="px-2 pb-1 pt-1.5 text-[11px] font-bold uppercase tracking-wide text-muted-foreground">
              {{ pl.auth.editorSection }}
            </p>
            <RouterLink
              to="/red"
              class="flex items-center gap-2 rounded-sm px-2 py-1.5 text-sm hover:bg-accent"
              data-testid="header-editor-login"
              @click="closeMenus"
            >
              <Newspaper class="h-4 w-4 text-muted-foreground" />
              {{ pl.auth.editorLogin }}
            </RouterLink>
            <RouterLink
              to="/red/rejestracja"
              class="flex items-center gap-2 rounded-sm px-2 py-1.5 text-sm hover:bg-accent"
              data-testid="header-editor-register"
              @click="closeMenus"
            >
              <Newspaper class="h-4 w-4 text-muted-foreground" />
              {{ pl.auth.editorRegister }}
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
        <AppButton
          v-for="item in moreItems"
          :key="item.path"
          :to="item.path"
          block
          class="justify-start"
          :variant="isActive(item.path) ? 'default' : 'ghost'"
          @click="closeMenus"
        >
          {{ item.label }}
        </AppButton>

        <ThemeToggle variant="full" class="mt-1" />

        <div v-if="!auth.isAuthenticated" class="mt-2 border-t pt-2">
          <AppButton to="/login" block variant="ghost" class="justify-start" @click="closeMenus">
            {{ pl.auth.userLogin }}
          </AppButton>
          <AppButton to="/login?mode=register" block variant="ghost" class="justify-start" @click="closeMenus">
            {{ pl.auth.userRegister }}
          </AppButton>
          <p class="px-3 pb-1 pt-2 text-[11px] font-bold uppercase tracking-wide text-muted-foreground">
            {{ pl.auth.editorSection }}
          </p>
          <AppButton to="/red" block variant="ghost" class="justify-start" @click="closeMenus">
            <Newspaper class="mr-2 h-4 w-4" />
            {{ pl.auth.editorLogin }}
          </AppButton>
          <AppButton to="/red/rejestracja" block variant="ghost" class="justify-start" @click="closeMenus">
            <Newspaper class="mr-2 h-4 w-4" />
            {{ pl.auth.editorRegister }}
          </AppButton>
        </div>
      </div>
    </nav>
  </header>

  <SearchDialog v-model:open="searchOpen" />
</template>
