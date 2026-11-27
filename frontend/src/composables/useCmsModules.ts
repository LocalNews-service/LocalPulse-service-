import {
  BookOpen,
  Building2,
  ClipboardList,
  FileText,
  History,
  LayoutDashboard,
  LayoutGrid,
  Megaphone,
  Rss,
  PlusCircle,
  Settings,
  ShieldAlert,
  User,
  Users,
  type LucideIcon,
} from "lucide-vue-next";

export interface CmsModule {
  id: string;
  path: string;
  label: string;
  icon: LucideIcon;
  group: string;
  hideFromNav?: boolean;
  badgeKey?: string;
}

export const userModules: CmsModule[] = [
  { id: "dashboard", path: "", label: "Panel główny", icon: LayoutDashboard, group: "Przegląd" },
  { id: "new-submission", path: "new", label: "Nowe zgłoszenie", icon: PlusCircle, group: "Zdarzenia" },
  { id: "submission-detail", path: "history/:id", label: "Szczegóły zgłoszenia", icon: History, group: "Zdarzenia", hideFromNav: true },
  { id: "history", path: "history", label: "Historia zgłoszeń", icon: History, group: "Zdarzenia" },
  { id: "marketplace", path: "marketplace", label: "Ogłoszenia lokalne", icon: Megaphone, group: "Ogłoszenia i firmy" },
  { id: "classifieds", path: "classifieds", label: "Proste ogłoszenia", icon: Megaphone, group: "Ogłoszenia i firmy" },
  { id: "classifieds-new", path: "classifieds/new", label: "Dodaj ogłoszenie", icon: Megaphone, group: "Ogłoszenia i firmy", hideFromNav: true },
  { id: "business", path: "business", label: "Moje firmy", icon: Building2, group: "Ogłoszenia i firmy" },
  { id: "business-new", path: "business/new", label: "Dodaj firmę", icon: Building2, group: "Ogłoszenia i firmy", hideFromNav: true },
  { id: "account", path: "account", label: "Moje konto", icon: User, group: "Konto" },
];

export function groupModules(modules: CmsModule[]): { group: string; items: CmsModule[] }[] {
  const groups = [...new Set(modules.filter((module) => !module.hideFromNav).map((module) => module.group))];
  return groups.map((group) => ({
    group,
    items: modules.filter((module) => !module.hideFromNav && module.group === group),
  }));
}

export function moduleHref(basePath: string, module: CmsModule): string {
  return module.path ? `${basePath}/${module.path}` : basePath;
}

export function isModuleActive(basePath: string, module: CmsModule, pathname: string): boolean {
  const href = moduleHref(basePath, module);
  if (!module.path) return pathname === basePath || pathname === `${basePath}/`;
  return pathname === href || pathname.startsWith(`${href}/`);
}

export const editorModules: CmsModule[] = [
  { id: "dashboard", path: "", label: "Panel redakcji", icon: LayoutDashboard, group: "Przegląd" },
  { id: "submissions", path: "submissions", label: "Zgłoszenia zdarzeń", icon: ClipboardList, group: "Moderacja", badgeKey: "pending" },
  { id: "classifieds", path: "classifieds", label: "Ogłoszenia", icon: Megaphone, group: "Moderacja", badgeKey: "classifiedsPending" },
  { id: "business", path: "business", label: "Katalog firm", icon: Building2, group: "Moderacja", badgeKey: "businessPending" },
  { id: "marketplace-ads", path: "marketplace-ads", label: "Moderacja ogłoszeń", icon: Megaphone, group: "Moderacja" },
  { id: "marketplace-reports", path: "reports", label: "Zgłoszenia naruszeń", icon: ShieldAlert, group: "Moderacja" },
  { id: "posts", path: "posts", label: "Artykuły", icon: FileText, group: "Treści" },
  { id: "post-new", path: "posts/new", label: "Nowy artykuł", icon: FileText, group: "Treści", hideFromNav: true },
  { id: "post-compose", path: "posts/compose/:submissionId", label: "Publikuj post", icon: FileText, group: "Treści", hideFromNav: true },
  { id: "aggregator", path: "aggregator", label: "Agregator treści", icon: Rss, group: "Treści", badgeKey: "aggregated" },
  { id: "site-pages", path: "site-pages", label: "Strony informacyjne", icon: BookOpen, group: "Treści" },
  { id: "portal", path: "portal", label: "Sekcje portalu", icon: LayoutGrid, group: "Treści" },
  { id: "users", path: "users", label: "Użytkownicy", icon: Users, group: "System" },
  { id: "settings", path: "settings", label: "Ustawienia", icon: Settings, group: "System" },
];
