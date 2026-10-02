import { Link } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Bell, CheckCheck } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { useAuth } from "@/contexts/AuthContext";
import {
  fetchNotifications,
  markAllNotificationsRead,
  markNotificationRead,
} from "@/Api/service/notifications.service";
import { cn } from "@/lib/utils";

function formatNotificationTime(value: string) {
  const createdAt = new Date(value).getTime();
  const diffMs = Date.now() - createdAt;
  const minutes = Math.max(0, Math.floor(diffMs / 60000));
  if (minutes < 1) return "teraz";
  if (minutes < 60) return `${minutes} min temu`;
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return `${hours} godz. temu`;
  return `${Math.floor(hours / 24)} d temu`;
}

export default function NotificationBell() {
  const { token, isAuthenticated } = useAuth();
  const queryClient = useQueryClient();

  const query = useQuery({
    queryKey: ["notifications"],
    enabled: isAuthenticated && Boolean(token),
    queryFn: () => fetchNotifications(token!, { limit: 8 }),
    refetchInterval: 45_000,
    staleTime: 15_000,
  });

  const markRead = useMutation({
    mutationFn: (id: string) => markNotificationRead(token!, id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["notifications"] }),
  });

  const markAll = useMutation({
    mutationFn: () => markAllNotificationsRead(token!),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["notifications"] }),
  });

  if (!isAuthenticated || !token) return null;

  const unread = query.data?.unreadCount ?? 0;
  const items = query.data?.items ?? [];

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="ghost" size="icon" className="relative h-9 w-9" aria-label="Powiadomienia">
          <Bell className="h-4 w-4" />
          {unread > 0 && (
            <span className="absolute -right-0.5 -top-0.5 min-w-4 rounded-full bg-alert px-1 text-[10px] font-bold leading-4 text-alert-foreground">
              {unread > 9 ? "9+" : unread}
            </span>
          )}
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-80">
        <div className="flex items-center justify-between px-2 py-1.5">
          <DropdownMenuLabel className="p-0">Powiadomienia</DropdownMenuLabel>
          {unread > 0 && (
            <Button
              variant="ghost"
              size="sm"
              className="h-7 gap-1 px-2 text-xs"
              disabled={markAll.isPending}
              onClick={() => markAll.mutate()}
            >
              <CheckCheck className="h-3.5 w-3.5" />
              Oznacz jako przeczytane
            </Button>
          )}
        </div>
        <DropdownMenuSeparator />

        {query.isLoading ? (
          <div className="p-4 text-sm text-muted-foreground">Ładowanie…</div>
        ) : items.length === 0 ? (
          <div className="p-4 text-sm text-muted-foreground">
            Brak powiadomień. Gdy redakcja zareaguje na zgłoszenie, zobaczysz to tutaj.
          </div>
        ) : (
          items.map((item) => (
            <DropdownMenuItem key={item.id} asChild className="cursor-pointer p-0">
              <Link
                to={item.link ?? "/user"}
                onClick={() => {
                  if (!item.isRead) markRead.mutate(item.id);
                }}
                className="block w-full px-3 py-2"
              >
                <div className="flex gap-2">
                  <span
                    className={cn(
                      "mt-1 h-2 w-2 shrink-0 rounded-full",
                      item.isRead ? "bg-muted" : "bg-primary"
                    )}
                  />
                  <div className="min-w-0">
                    <p className="line-clamp-1 text-sm font-semibold">{item.title}</p>
                    <p className="line-clamp-2 text-xs text-muted-foreground">{item.message}</p>
                    <p className="mt-1 text-[10px] uppercase tracking-wide text-muted-foreground/80">
                      {formatNotificationTime(item.createdAt)}
                    </p>
                  </div>
                </div>
              </Link>
            </DropdownMenuItem>
          ))
        )}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
