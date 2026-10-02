import { Link, useLocation } from "react-router-dom";
import { LogOut, User, Settings, MessageSquare, Heart } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { useAuth } from "@/contexts/AuthContext";
import { getLoginUrl } from "@/middleware/authRedirects";
import pl from "@/i18n/pl";

export default function UserMenu() {
  const { user, isEditor, logout } = useAuth();
  const location = useLocation();

  if (!user) {
    const loginHref = getLoginUrl({
      mode: "login",
      redirect:
        location.pathname === "/"
          ? undefined
          : location.pathname + location.search,
    });

    return (
      <Button variant="default" size="sm" asChild>
        <Link to={loginHref}>{pl.auth.signIn}</Link>
      </Button>
    );
  }

  const panelPath = isEditor ? "/editor" : "/user";

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="ghost" size="icon" className="h-9 w-9 rounded-full">
          <Avatar className="h-8 w-8">
            <AvatarFallback>
              {user.name?.charAt(0).toUpperCase() || "U"}
            </AvatarFallback>
          </Avatar>
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end">
        <div className="px-2 py-1.5 text-sm">
          <div className="font-medium">{user.name || pl.cms.guestUser}</div>
          <div className="text-xs text-muted-foreground">{user.email}</div>
        </div>
        <DropdownMenuSeparator />
        <DropdownMenuItem asChild>
          <Link to={panelPath}>
            <User className="mr-2 h-4 w-4" />
            {isEditor ? pl.cms.editorPanelLabel : pl.cms.panelLabel}
          </Link>
        </DropdownMenuItem>
        {!isEditor && (
          <>
            <DropdownMenuItem asChild>
              <Link to="/favorites">
                <Heart className="mr-2 h-4 w-4" />
                Obserwowane ogłoszenia
              </Link>
            </DropdownMenuItem>
            <DropdownMenuItem asChild>
              <Link to="/messages">
                <MessageSquare className="mr-2 h-4 w-4" />
                Wiadomości ogłoszeń
              </Link>
            </DropdownMenuItem>
          </>
        )}
        {isEditor && (
          <DropdownMenuItem asChild>
            <Link to="/editor/settings">
              <Settings className="mr-2 h-4 w-4" />
              Ustawienia redaktora
            </Link>
          </DropdownMenuItem>
        )}
        <DropdownMenuSeparator />
        <DropdownMenuItem onClick={logout}>
          <LogOut className="mr-2 h-4 w-4" />
          {pl.cms.logout}
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
