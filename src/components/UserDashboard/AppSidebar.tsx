import {
  LayoutDashboard,
  PlusCircle,
  History,
  LogOut,
} from "lucide-react";
import { Link, useLocation, useNavigate } from "react-router-dom";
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

const navItems = [
  { icon: LayoutDashboard, label: "Panel główny", href: "/user/" },
  { icon: PlusCircle, label: "Nowe zgłoszenie", href: "/user/new" },
  { icon: History, label: "Historia", href: "/user/history" },
];

export function AppSidebar() {
  const { pathname } = useLocation();
  const navigate = useNavigate();
  const { user, logout } = useAuth();

  const displayName = user?.name?.trim() || user?.email || pl.cms.guestUser;

  const handleLogout = () => {
    logout();
    navigate("/login");
  };

  return (
    <Sidebar className="border-r border-border">
      <SidebarHeader className="p-6">
        <div className="flex items-center gap-3">
          <div className="bg-primary rounded-xl p-2">
            <PlusCircle className="text-primary-foreground h-6 w-6" />
          </div>
          <span className="font-headline font-bold text-xl text-primary tracking-tight">
            Aktualności<span className="text-foreground">Submitter</span>
          </span>
        </div>
      </SidebarHeader>
      <SidebarSeparator />
      <SidebarContent>
        <SidebarGroup>
          <SidebarGroupLabel className="px-6 mb-2">Główne Menu</SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu>
              {navItems.map((item) => (
                <SidebarMenuItem key={item.href}>
                  <SidebarMenuButton
                    asChild
                    isActive={
                      pathname === item.href ||
                      pathname === item.href.replace(/\/$/, "")
                    }
                    tooltip={item.label}
                    className="px-6 py-6 h-auto transition-all"
                  >
                    <Link to={item.href} className="flex items-center gap-3">
                      <item.icon className="h-5 w-5" />
                      <span className="font-medium">{item.label}</span>
                    </Link>
                  </SidebarMenuButton>
                </SidebarMenuItem>
              ))}
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>
      </SidebarContent>
      <SidebarFooter className="p-6">
        <div className="bg-slate-50 rounded-2xl p-4 mb-4 border border-border">
          <p className="text-xs text-muted-foreground mb-2">{pl.cms.loggedAs}</p>
          <p className="text-sm font-semibold">{displayName}</p>
        </div>
        <SidebarMenuButton
          type="button"
          onClick={handleLogout}
          className="text-destructive hover:text-destructive hover:bg-red-50 px-6 py-6 h-auto w-full"
        >
          <LogOut className="h-5 w-5 mr-3" />
          <span className="font-medium">{pl.cms.logout}</span>
        </SidebarMenuButton>
      </SidebarFooter>
    </Sidebar>
  );
}
