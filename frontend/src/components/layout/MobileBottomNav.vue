<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import { Heart, Home, Plus, Search, User } from "lucide-vue-next";
import { useAuthStore } from "@/stores/auth";
import { getLoginUrl } from "@/lib/auth-redirects";

const route = useRoute();
const auth = useAuthStore();

interface Tab {
  key: string;
  label: string;
  to: string;
  icon: typeof Home;
  matches: (path: string) => boolean;
}

const tabs = computed<Tab[]>(() => [
  {
    key: "home",
    label: "Start",
    to: "/",
    icon: Home,
    matches: (path) => path === "/" || path.startsWith("/artykuly") || path.startsWith("/kategoria"),
  },
  {
    key: "search",
    label: "Szukaj",
    to: "/szukaj",
    icon: Search,
    matches: (path) => path === "/szukaj",
  },
  {
    key: "add",
    label: "Dodaj",
    to: auth.isAuthenticated ? "/ads/new" : getLoginUrl({ mode: "login", redirect: "/ads/new" }),
    icon: Plus,
    matches: (path) => path === "/ads/new",
  },
  {
    key: "favorites",
    label: "Ulubione",
    to: auth.isAuthenticated ? "/favorites" : getLoginUrl({ mode: "login", redirect: "/favorites" }),
    icon: Heart,
    matches: (path) => path === "/favorites",
  },
  {
    key: "account",
    label: "Konto",
    to: auth.isAuthenticated ? (auth.isEditor ? "/editor" : "/user") : getLoginUrl({ mode: "login" }),
    icon: User,
    matches: (path) => path.startsWith("/user") || path.startsWith("/editor") || path.startsWith("/login"),
  },
]);

function isActive(tab: Tab): boolean {
  return tab.matches(route.path);
}
</script>

<template>
  <nav
    class="fixed inset-x-0 bottom-0 z-50 border-t bg-card/95 pb-[env(safe-area-inset-bottom)] backdrop-blur supports-[backdrop-filter]:bg-card/85 md:hidden"
    aria-label="Nawigacja mobilna"
    data-testid="mobile-bottom-nav"
  >
    <ul class="grid grid-cols-5">
      <li v-for="tab in tabs" :key="tab.key">
        <RouterLink
          :to="tab.to"
          class="flex h-14 flex-col items-center justify-center gap-0.5 text-[11px] font-semibold transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring"
          :class="isActive(tab) ? 'text-primary' : 'text-muted-foreground hover:text-foreground'"
          :aria-current="isActive(tab) ? 'page' : undefined"
          :data-testid="`bottom-nav-${tab.key}`"
        >
          <component
            :is="tab.icon"
            class="h-5 w-5"
            :class="isActive(tab) && 'fill-current'"
            aria-hidden="true"
          />
          <span>{{ tab.label }}</span>
        </RouterLink>
      </li>
    </ul>
  </nav>
</template>
