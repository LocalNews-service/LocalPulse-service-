import { Link, useLocation, useNavigate } from "react-router-dom";
import { LogOut } from "lucide-react";
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupContent,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarSeparator,
} from "@/components/ui/sidebar";
import { useAuth } from "@/contexts/AuthContext";
import pl from "@/i18n/pl";
import type { CmsModuleDefinition } from "@/cms/types";

interface CmsSidebarProps {
  modules: CmsModuleDefinition[];
  basePath: string;
  brand: { title: string; subtitle?: string; icon: React.ComponentType<{ className?: string }> };
  badges?: Record<string, number>;
  logoutRedirect?: string;
}

export function CmsSidebar({
  modules,
  basePath,
  brand,
  badges = {},
  logoutRedirect = "/login",
}: CmsSidebarProps) {
  const { pathname } = useLocation();
  const navigate = useNavigate();
  const { user, logout } = useAuth();

  const displayName = user?.name?.trim() || user?.email || pl.cms.guestUser;
  const navModules = modules.filter((m) => !m.hideFromNav);

  const groups = [...new Set(navModules.map((m) => m.group))];

  const isActive = (mod: CmsModuleDefinition) => {
    const href = mod.index ? basePath : `${basePath}/${mod.path}`;
    if (mod.index) return pathname === basePath || pathname === `${basePath}/`;
    return pathname === href || pathname.startsWith(`${href}/`);
  };

  return (
    <Sidebar className="border-r border-border">
      <SidebarHeader className="p-6">
        <div className="flex items-center gap-3">
          <div className="bg-primary rounded-xl p-2">
            <brand.icon className="text-primary-foreground h-6 w-6" />
          </div>
          <span className="font-headline font-bold text-xl text-primary tracking-tight">
            {brand.title}
            {brand.subtitle && (
              <span className="text-foreground">{brand.subtitle}</span>
            )}
          </span>
        </div>
      </SidebarHeader>
      <SidebarSeparator />
      <SidebarContent>
        {groups.map((group) => (
          <SidebarGroup key={group}>
            <SidebarGroupLabel className="px-6 mb-2">{group}</SidebarGroupLabel>
            <SidebarGroupContent>
              <SidebarMenu>
                {navModules
                  .filter((m) => m.group === group)
                  .map((mod) => {
                    const href = mod.index ? basePath : `${basePath}/${mod.path}`;
                    const badge = mod.badgeKey ? badges[mod.badgeKey] : 0;
                    return (
                      <SidebarMenuItem key={mod.id}>
                        <SidebarMenuButton
                          asChild
                          isActive={isActive(mod)}
                          tooltip={mod.label}
                          className="px-6 py-6 h-auto transition-all"
                        >
                          <Link to={href} className="flex items-center gap-3 w-full">
                            <mod.icon className="h-5 w-5 shrink-0" />
                            <span className="font-medium flex-1">{mod.label}</span>
                            {badge > 0 && (
                              <span className="text-xs font-bold bg-primary text-primary-foreground rounded-full px-2 py-0.5">
                                {badge}
                              </span>
                            )}
                          </Link>
                        </SidebarMenuButton>
                      </SidebarMenuItem>
                    );
                  })}
              </SidebarMenu>
            </SidebarGroupContent>
          </SidebarGroup>
        ))}
      </SidebarContent>
      <SidebarFooter className="p-6">
        <div className="bg-muted rounded-2xl p-4 mb-4 border border-border">
          <p className="text-xs text-muted-foreground mb-2">{pl.cms.loggedAs}</p>
          <p className="text-sm font-semibold">{displayName}</p>
        </div>
        <SidebarMenuButton
          type="button"
          onClick={() => {
            logout();
            navigate(logoutRedirect, { replace: true });
          }}
          className="text-destructive hover:text-destructive hover:bg-red-50 px-6 py-6 h-auto w-full"
        >
          <LogOut className="h-5 w-5 mr-3" />
          <span className="font-medium">{pl.cms.logout}</span>
        </SidebarMenuButton>
      </SidebarFooter>
    </Sidebar>
  );
}
