import { useState } from "react";
import { Link, useLocation } from "react-router-dom";
import { Menu, X, Search, Radio, ChevronDown } from "lucide-react";
import { Button } from "@/components/ui/button";
import SearchDialog from "@/components/SearchDialog";
import UserMenu from "@/components/UserMenu";
import NotificationBell from "@/components/NotificationBell";
import { useAuth } from "@/contexts/AuthContext";
import pl from "@/i18n/pl";
import {
  DropdownMenu,
  DropdownMenuTrigger,
  DropdownMenuContent,
  DropdownMenuItem,
} from "@/components/ui/dropdown-menu";

export default function Header() {
  const [mobileOpen, setMobileOpen] = useState(false);
  const [searchOpen, setSearchOpen] = useState(false);

  const location = useLocation();
  const { isAdmin, isAuthenticated } = useAuth();

  const navItems = [
    { path: "/", label: pl.nav.home },
    { path: "/sekcje", label: pl.nav.sections },
    { path: "/categories", label: pl.nav.category },
    { path: "/ads", label: "Ogłoszenia" },
    { path: "/mapa", label: pl.nav.map },
    ...(isAdmin ? [{ path: "/admin", label: pl.nav.admin }] : []),
  ];

  return (
    <>
      <header className="public-header sticky top-0 z-50 border-b bg-card/95 backdrop-blur supports-[backdrop-filter]:bg-card/80">
        <div className="public-ticker text-alert-foreground overflow-hidden">
          <div className="container flex items-center gap-2 py-1 text-xs font-semibold">
            <span className="flex shrink-0 items-center gap-1">
              <Radio className="h-3 w-3 animate-pulse-live" />
              {pl.hero.live}
            </span>
            <div className="overflow-hidden whitespace-nowrap">
              <span className="inline-block animate-[slide-in_0.5s_ease-out]">
                {pl.header.breakingTicker}
              </span>
            </div>
          </div>
        </div>

        <div className="container flex h-14 items-center justify-between">
          <Link to="/" className="flex items-center gap-2">
            <div className="h-8 w-8 rounded-full bg-primary" aria-hidden />
            <span className="text-xl font-black tracking-tight">
              {pl.branding.logoPrefix}
              <span className="text-primary">{pl.branding.logoSuffix}</span>
            </span>
          </Link>

          <nav className="hidden items-center gap-1 md:flex">
            {navItems.map((item) => (
              <Link key={item.path} to={item.path}>
                <Button
                  variant={
                    location.pathname === item.path ? "default" : "ghost"
                  }
                  size="sm"
                  className="text-sm font-medium data-[active]:bg-primary"
                >
                  {item.label}
                </Button>
              </Link>
            ))}
          </nav>

          <div className="flex items-center gap-2">
            <Button
              variant="ghost"
              size="icon"
              className="h-9 w-9"
              onClick={() => setSearchOpen(true)}
              aria-label={pl.search.title}
            >
              <Search className="h-4 w-4" />
            </Button>

            {isAuthenticated ? (
              <>
                <NotificationBell />
                <UserMenu />
              </>
            ) : (
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button
                    variant="outline"
                    className="hidden items-center gap-2 md:flex"
                  >
                    {pl.auth.signIn}
                    <ChevronDown className="h-4 w-4" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end" className="w-64">
                  <DropdownMenuItem asChild>
                    <Link to="/login">{pl.auth.userLogin}</Link>
                  </DropdownMenuItem>
                  <DropdownMenuItem asChild>
                    <Link to="/login?mode=register">
                      {pl.auth.userRegister}
                    </Link>
                  </DropdownMenuItem>

                </DropdownMenuContent>
              </DropdownMenu>
            )}

            <Button
              variant="ghost"
              size="icon"
              className="h-9 w-9 md:hidden"
              onClick={() => setMobileOpen(!mobileOpen)}
              aria-label={pl.header.menu}
            >
              {mobileOpen ? (
                <X className="h-4 w-4" />
              ) : (
                <Menu className="h-4 w-4" />
              )}
            </Button>
          </div>
        </div>

        {mobileOpen && (
          <nav className="animate-slide-in border-t bg-card md:hidden">
            <div className="container flex flex-col gap-1 py-2">
              {navItems.map((item) => (
                <Link
                  key={item.path}
                  to={item.path}
                  onClick={() => setMobileOpen(false)}
                >
                  <Button
                    variant={
                      location.pathname === item.path ? "default" : "ghost"
                    }
                    className="w-full justify-start"
                  >
                    {item.label}
                  </Button>
                </Link>
              ))}

              {!isAuthenticated && (
                <div className="mt-2 border-t pt-2">
                  <Link to="/login" onClick={() => setMobileOpen(false)}>
                    <Button variant="ghost" className="w-full justify-start">
                      {pl.auth.userLogin}
                    </Button>
                  </Link>
                  <Link
                    to="/login?mode=register"
                    onClick={() => setMobileOpen(false)}
                  >
                    <Button variant="ghost" className="w-full justify-start">
                      {pl.auth.userRegister}
                    </Button>
                  </Link>

                </div>
              )}
            </div>
          </nav>
        )}
      </header>

      <SearchDialog open={searchOpen} onOpenChange={setSearchOpen} />
    </>
  );
}
