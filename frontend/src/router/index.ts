import { createRouter, createWebHistory, type RouteRecordRaw } from "vue-router";
import { useAuthStore } from "@/stores/auth";
import { getEditorLoginUrl, getLoginUrl, isCmsRoute, resolveLegacyCmsPath } from "@/lib/auth-redirects";
import { readListState } from "@/lib/list-state";
import { clearDirty, confirmNavigation } from "@/lib/unsaved";

const UserLayout = () => import("@/components/cms/UserCmsLayout.vue");
const EditorLayout = () => import("@/components/cms/EditorCmsLayout.vue");
const PublicLayout = () => import("@/components/layout/PublicLayout.vue");

const routes: RouteRecordRaw[] = [
  {
    path: "/",
    component: PublicLayout,
    children: [
      { path: "", name: "home", component: () => import("@/views/public/HomeView.vue") },
      { path: "kategoria/:slug", name: "category", component: () => import("@/views/public/CategoryView.vue") },
      { path: "categories", name: "categories", component: () => import("@/views/public/CategoriesView.vue") },
      { path: "sekcje", name: "sections", component: () => import("@/views/public/PortalSectionsView.vue") },
      { path: "artykuly/:slug", name: "article", component: () => import("@/views/public/ArticleView.vue") },
      { path: "autor/:slug", name: "author", component: () => import("@/views/public/AuthorView.vue") },
      { path: "temat/:slug", name: "tag", component: () => import("@/views/public/TagView.vue") },
      { path: "wideo", name: "video", component: () => import("@/views/public/SeriesView.vue") },
      { path: "wideo/:slug", name: "video-detail", component: () => import("@/views/public/SeriesView.vue"), props: true },
      { path: "programy", name: "series", component: () => import("@/views/public/SeriesView.vue") },
      { path: "programy/:slug", name: "series-detail", component: () => import("@/views/public/SeriesView.vue"), props: true },
      { path: "dla-ciebie", name: "for-you", component: () => import("@/views/public/ForYouView.vue") },
      {
        path: "newsletter/potwierdz",
        name: "newsletter-confirm",
        component: () => import("@/views/public/NewsletterConfirmView.vue"),
      },
      {
        path: "newsletter/wypisz",
        name: "newsletter-unsubscribe",
        component: () => import("@/views/public/NewsletterConfirmView.vue"),
      },
      { path: "szukaj", name: "search", component: () => import("@/views/public/SearchResultsView.vue") },
      { path: "mapa", name: "map", component: () => import("@/views/public/MapView.vue") },
      { path: "o-nas", name: "about", component: () => import("@/views/info/InfoView.vue"), props: { pageKey: "o-nas" } },
      { path: "redakcja", name: "editorial", component: () => import("@/views/info/InfoView.vue"), props: { pageKey: "redakcja" } },
      { path: "reklama", name: "advertising", component: () => import("@/views/info/InfoView.vue"), props: { pageKey: "reklama" } },
      { path: "kontakt", name: "contact", component: () => import("@/views/info/InfoView.vue"), props: { pageKey: "kontakt" } },
      {
        path: "polityka-prywatnosci",
        name: "privacy",
        component: () => import("@/views/info/InfoView.vue"),
        props: { pageKey: "polityka-prywatnosci" },
      },
      {
        path: "regulamin",
        name: "terms",
        component: () => import("@/views/info/InfoView.vue"),
        props: { pageKey: "regulamin" },
      },
      {
        path: "ogloszenia",
        name: "classifieds-index",
        component: () => import("@/views/public/ClassifiedsIndexView.vue"),
      },
      {
        path: "ogloszenia/:action",
        name: "classifieds",
        component: () => import("@/views/public/ClassifiedsIndexView.vue"),
      },
      {
        path: "katalog-firm",
        name: "business-index",
        component: () => import("@/views/public/BusinessDirectoryView.vue"),
      },
      {
        path: "katalog-firm/firmy",
        name: "business-list",
        component: () => import("@/views/public/BusinessListView.vue"),
      },
      {
        path: "firma/:slug",
        name: "business-detail",
        component: () => import("@/views/public/BusinessDetailView.vue"),
      },
      {
        path: "katalog-firm/:action",
        name: "business",
        component: () => import("@/views/public/BusinessDirectoryView.vue"),
      },
      {
        path: "wydarzenia",
        name: "highlights",
        component: () => import("@/views/public/HighlightsView.vue"),
      },
      {
        path: "ogloszenia/:city",
        name: "city-landing",
        component: () => import("@/views/public/CityLandingView.vue"),
      },
      { path: "ads", name: "ads", component: () => import("@/views/marketplace/MarketplaceAdsView.vue") },
      {
        path: "ads/new",
        name: "ads-new",
        component: () => import("@/views/marketplace/AdWizardView.vue"),
        meta: { requiresAuth: true },
      },
      {
        path: "ads/:id/edit",
        name: "ads-edit",
        component: () => import("@/views/marketplace/MarketplaceAdFormView.vue"),
        meta: { requiresAuth: true },
      },
      { path: "ads/:id", name: "ads-detail", component: () => import("@/views/marketplace/MarketplaceAdDetailView.vue") },
      {
        path: "messages",
        name: "messages",
        component: () => import("@/views/marketplace/MarketplaceMessagesView.vue"),
        meta: { requiresAuth: true },
      },
      {
        path: "messages/:userId",
        name: "messages-thread",
        component: () => import("@/views/marketplace/MarketplaceMessagesView.vue"),
        meta: { requiresAuth: true },
      },
      {
        path: "favorites",
        name: "favorites",
        component: () => import("@/views/marketplace/MarketplaceFavoritesView.vue"),
        meta: { requiresAuth: true },
      },
      { path: "login", name: "login", component: () => import("@/views/auth/AuthView.vue"), meta: { guestOnly: true } },
      {
        path: "register",
        name: "register",
        component: () => import("@/views/auth/AuthView.vue"),
        meta: { guestOnly: true },
      },
      { path: "rejestracja", name: "register-alias", redirect: "/register" },
      { path: "red", name: "editor-login", component: () => import("@/views/auth/EditorAuthView.vue"), meta: { guestOnly: true } },
      {
        path: "red/rejestracja",
        name: "editor-register",
        component: () => import("@/views/auth/EditorAuthView.vue"),
        meta: { guestOnly: true },
      },
      {
        path: "zglos",
        name: "submit",
        component: () => import("@/views/public/SubmitReportView.vue"),
        meta: { requiresAuth: true },
      },
      {
        path: "moje-zgloszenia",
        name: "my-submissions",
        component: () => import("@/views/public/MySubmissionsView.vue"),
        meta: { requiresAuth: true },
      },
      { path: "strona-nie-istnieje", name: "not-found-explicit", component: () => import("@/views/public/NotFoundView.vue") },
      { path: ":pathMatch(.*)*", name: "not-found", component: () => import("@/views/public/NotFoundView.vue") },
    ],
  },
  {
    path: "/user",
    component: UserLayout,
    meta: { requiresAuth: true, requiresRole: "user" },
    children: [
      { path: "", name: "user-dashboard", component: () => import("@/views/user/UserDashboardView.vue") },
      { path: "new", name: "user-new", component: () => import("@/views/user/UserNewSubmissionView.vue") },
      { path: "history", name: "user-history", component: () => import("@/views/user/UserHistoryView.vue") },
      { path: "history/:id", name: "user-history-detail", component: () => import("@/views/user/UserSubmissionDetailView.vue") },
      { path: "marketplace", name: "user-marketplace", component: () => import("@/views/user/UserMarketplaceView.vue") },
      { path: "classifieds", name: "user-classifieds", component: () => import("@/views/user/UserClassifiedsView.vue") },
      { path: "classifieds/new", name: "user-classifieds-new", component: () => import("@/views/user/UserClassifiedNewView.vue") },
      { path: "business", name: "user-business", component: () => import("@/views/user/UserBusinessView.vue") },
      { path: "business/new", name: "user-business-new", component: () => import("@/views/user/UserBusinessNewView.vue") },
      { path: "account", name: "user-account", component: () => import("@/views/user/UserAccountView.vue") },
    ],
  },
  {
    path: "/editor",
    component: EditorLayout,
    meta: { requiresAuth: true, requiresRole: "editor" },
    children: [
      { path: "", name: "editor-dashboard", component: () => import("@/views/editor/EditorDashboardView.vue") },
      { path: "submissions", name: "editor-submissions", component: () => import("@/views/editor/EditorSubmissionsView.vue") },
      { path: "classifieds", name: "editor-classifieds", component: () => import("@/views/editor/EditorClassifiedsView.vue") },
      { path: "business", name: "editor-business", component: () => import("@/views/editor/EditorBusinessView.vue") },
      {
        path: "marketplace-ads",
        name: "editor-marketplace-ads",
        component: () => import("@/views/editor/EditorMarketplaceAdsView.vue"),
      },
      {
        path: "reports",
        name: "editor-reports",
        component: () => import("@/views/editor/EditorMarketplaceReportsView.vue"),
      },
      { path: "posts", name: "editor-posts", component: () => import("@/views/editor/EditorPostsView.vue") },
      { path: "posts/new", name: "editor-post-new", component: () => import("@/views/editor/EditorPostNewView.vue") },
      {
        path: "posts/compose/:submissionId",
        name: "editor-post-compose",
        component: () => import("@/views/editor/EditorPostComposeView.vue"),
      },
      {
        path: "aggregator",
        name: "editor-aggregator",
        component: () => import("@/views/editor/EditorAggregatorView.vue"),
      },
      { path: "site-pages", name: "editor-site-pages", component: () => import("@/views/editor/EditorSitePagesView.vue") },
      { path: "portal", name: "editor-portal", component: () => import("@/views/editor/EditorPortalView.vue") },
      { path: "users", name: "editor-users", component: () => import("@/views/editor/EditorUsersView.vue") },
      { path: "settings", name: "editor-settings", component: () => import("@/views/editor/EditorSettingsView.vue") },
    ],
  },
  {
    path: "/usercms/:pathMatch(.*)*",
    name: "legacy-usercms",
    redirect: (to) => resolveLegacyCmsPath(to.path),
  },
  {
    path: "/editorcms/:pathMatch(.*)*",
    name: "legacy-editorcms",
    redirect: (to) => resolveLegacyCmsPath(to.path),
  },
  { path: "/user/", redirect: "/user" },
  { path: "/usercms", redirect: "/user" },
  { path: "/editorcms", redirect: "/editor" },
  { path: "/admin/:pathMatch(.*)*", redirect: "/editor" },
];

export const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior(to, from, savedPosition) {
    if (savedPosition) return savedPosition;
    if (to.hash) return { el: to.hash, behavior: "smooth" };
    if (to.name === "article" && from.fullPath) {
      return { top: 0, behavior: "auto" };
    }
    if (from.name === "article" && to.fullPath) {
      const state = readListState(to.fullPath);
      if (state) return { top: state.scrollY, behavior: "auto" };
    }
    return { top: 0 };
  },
});

/**
 * Moves a page address to the URL the page should have: `/api/login` (an API
 * prefix a proxy left in the address) becomes `/login`.
 */
router.beforeEach((to, from, next) => {
  if (to.fullPath !== from.fullPath && !confirmNavigation()) {
    next(false);
    return;
  }
  next();
});

router.beforeEach(async (to) => {
  const auth = useAuthStore();
  if (!auth.isAuthenticated && (!auth.isLoading || !auth.token)) {
    await auth.restore();
  }

  const requiresAuth = to.matched.some((record) => record.meta.requiresAuth);
  const requiresRole = to.matched
    .map((record) => record.meta.requiresRole as "user" | "editor" | undefined)
    .filter(Boolean)
    .pop();
  const guestOnly = to.matched.some((record) => record.meta.guestOnly);

  if (requiresAuth && !auth.isAuthenticated) {
    return getLoginUrl({ mode: "login", redirect: to.fullPath });
  }

  if (requiresRole === "editor" && !auth.isEditor) {
    return auth.isAuthenticated ? "/user" : getEditorLoginUrl(to.fullPath);
  }

  if (guestOnly && auth.isAuthenticated) {
    return auth.isEditor ? "/editor" : "/user";
  }

  if (to.path.startsWith("/user") && auth.isEditor) {
    return "/editor";
  }

  if (isCmsRoute(to.path) && !auth.isAuthenticated) {
    return to.path.startsWith("/editor") || to.path.startsWith("/editorcms")
      ? getEditorLoginUrl(to.fullPath)
      : getLoginUrl({ mode: "login", redirect: to.fullPath });
  }

  return true;
});

router.afterEach(() => {
  clearDirty();
});
