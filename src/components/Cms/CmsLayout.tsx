import { Outlet } from "react-router-dom";
import { SidebarProvider, SidebarInset, SidebarTrigger } from "@/components/ui/sidebar";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { useAuth } from "@/contexts/AuthContext";
import pl from "@/i18n/pl";

interface CmsLayoutProps {
  sidebar: React.ReactNode;
  panelLabel: string;
  welcomeTitle?: string;
  extra?: React.ReactNode;
  children?: React.ReactNode;
}

export default function CmsLayout({
  sidebar,
  panelLabel,
  welcomeTitle = pl.cms.welcomeBack,
  extra,
  children,
}: CmsLayoutProps) {
  const { user } = useAuth();
  const displayName = user?.name?.trim() || user?.email || pl.cms.guestUser;
  const initials =
    displayName
      .split(/\s+/)
      .map((part) => part[0])
      .join("")
      .slice(0, 2)
      .toUpperCase() || "?";

  return (
    <SidebarProvider>
      <div className="flex h-screen w-full overflow-hidden bg-background font-body">
        {sidebar}
        <SidebarInset className="flex flex-col flex-1 overflow-auto bg-[#f8f9fc]">
          <header className="sticky top-0 z-40 flex h-16 shrink-0 items-center justify-between gap-2 border-b bg-white/80 backdrop-blur-md px-4 md:px-8">
            <div className="flex items-center gap-2">
              <SidebarTrigger className="hover:bg-slate-100" />
              <div className="h-6 w-px bg-border mx-2 hidden md:block" />
              <h2 className="font-headline font-bold text-lg text-slate-800 hidden md:block">
                {welcomeTitle}
              </h2>
            </div>

            <div className="flex items-center gap-3">
              <div className="text-right hidden sm:block">
                <p className="text-sm font-bold leading-none">{displayName}</p>
                <p className="text-[10px] text-muted-foreground uppercase font-black tracking-wider">
                  {panelLabel}
                </p>
              </div>
              <Avatar className="h-9 w-9 border-2 border-primary/10">
                <AvatarFallback className="bg-primary/5 text-primary font-bold">
                  {initials}
                </AvatarFallback>
              </Avatar>
            </div>
          </header>

          <main className="flex-1 p-4 md:p-8">
            {children ?? <Outlet />}
          </main>

          {extra}
        </SidebarInset>
      </div>
    </SidebarProvider>
  );
}
