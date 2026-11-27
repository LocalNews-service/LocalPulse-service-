<script setup lang="ts">
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { LogOut, type LucideIcon } from "lucide-vue-next";
import { groupModules, isModuleActive, moduleHref, type CmsModule } from "@/composables/useCmsModules";
import { useAuthStore } from "@/stores/auth";
import pl from "@/i18n/pl";

const props = withDefaults(
  defineProps<{
    modules: CmsModule[];
    basePath: string;
    brand: { title: string; subtitle?: string; icon: LucideIcon };
    logoutRedirect?: string;
    badges?: Record<string, number>;
  }>(),
  { logoutRedirect: "/login", badges: () => ({}) },
);

const auth = useAuthStore();
const route = useRoute();
const router = useRouter();

const groups = computed(() => groupModules(props.modules));
const displayName = computed(() => auth.user?.name?.trim() || auth.user?.email || pl.cms.guestUser);

async function handleLogout(): Promise<void> {
  await auth.logout();
  await router.push(props.logoutRedirect);
}
</script>

<template>
  <aside class="cms-sidebar flex w-full shrink-0 flex-col border-r border-border bg-card lg:w-72">
    <div class="p-6">
      <RouterLink :to="props.basePath" class="flex items-center gap-3">
        <span class="cms-sidebar-logo grid h-11 w-11 place-items-center rounded-xl">
          <component :is="props.brand.icon" class="h-6 w-6" />
        </span>
        <span class="text-xl font-black tracking-tight">
          {{ props.brand.title }}<span class="cms-sidebar-suffix">{{ props.brand.subtitle }}</span>
        </span>
      </RouterLink>
    </div>

    <nav class="flex-1 space-y-6 overflow-y-auto px-4 pb-6">
      <div v-for="group in groups" :key="group.group">
        <p class="mb-2 px-2 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
          {{ group.group }}
        </p>
        <RouterLink
          v-for="module in group.items"
          :key="module.id"
          :to="moduleHref(props.basePath, module)"
          class="mb-1 flex items-center gap-3 rounded-xl px-3 py-3 text-sm font-medium transition-colors"
          :class="
            isModuleActive(props.basePath, module, route.path)
              ? 'cms-nav-active'
              : 'text-foreground/80 hover:bg-accent'
          "
        >
          <component :is="module.icon" class="h-5 w-5 shrink-0" />
          <span class="flex-1">{{ module.label }}</span>
          <span
            v-if="module.badgeKey && (props.badges[module.badgeKey] ?? 0) > 0"
            class="rounded-full bg-alert px-2 py-0.5 text-[10px] font-bold text-alert-foreground"
          >
            {{ props.badges[module.badgeKey] }}
          </span>
        </RouterLink>
      </div>
    </nav>

    <div class="border-t border-border p-4">
      <div class="mb-3 rounded-2xl border border-border bg-muted p-4">
        <p class="mb-1 text-xs text-muted-foreground">{{ pl.cms.loggedAs }}</p>
        <p class="truncate text-sm font-semibold">{{ displayName }}</p>
      </div>
      <button
        type="button"
        class="flex w-full items-center gap-3 rounded-xl px-3 py-3 text-sm font-medium text-destructive transition-colors hover:bg-destructive/10"
        data-testid="cms-logout"
        @click="handleLogout"
      >
        <LogOut class="h-5 w-5" />
        {{ pl.cms.logout }}
      </button>
    </div>
  </aside>
</template>
