import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Bell } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
} from "@/components/ui/dialog";
import { fetchNotificationConfig } from "@/Api/service/portal.service";

const DEFAULT_IMAGE =
  "https://onesignal.com/assets/common/permission-dialog-chrome.png";

export default function NotificationPrompt() {
  const [open, setOpen] = useState(false);

  const { data: config } = useQuery({
    queryKey: ["notification-config"],
    queryFn: fetchNotificationConfig,
    staleTime: 60_000,
  });

  if (config && !config.fabEnabled) return null;

  const title = config?.title ?? "Odblokuj powiadomienia";
  const subtitle =
    config?.subtitle ??
    "Wykonaj te instrukcje, aby zezwolić na powiadomienia";
  const imageUrl = config?.instructionImageUrl ?? DEFAULT_IMAGE;

  const requestPermission = async () => {
    if (!("Notification" in window)) {
      setOpen(true);
      return;
    }
    if (Notification.permission === "granted") return;
    if (Notification.permission === "denied") {
      setOpen(true);
      return;
    }
    await Notification.requestPermission();
    if (Notification.permission === "denied") setOpen(true);
  };

  return (
    <>
      <button
        type="button"
        onClick={() => {
          void requestPermission();
          if (Notification?.permission === "denied") setOpen(true);
        }}
        className="fixed bottom-6 right-6 z-40 h-14 w-14 rounded-full bg-primary text-primary-foreground shadow-lg hover:bg-primary/90 transition-colors flex items-center justify-center"
        aria-label={title}
      >
        <Bell className="h-6 w-6" />
      </button>

      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent className="max-w-lg">
          <DialogHeader>
            <DialogTitle>{title}</DialogTitle>
            <DialogDescription>{subtitle}</DialogDescription>
          </DialogHeader>

          <div className="rounded-lg border overflow-hidden bg-muted">
            <img
              src={imageUrl}
              alt="Instrukcja odblokowania powiadomień w przeglądarce"
              className="w-full h-auto"
            />
          </div>

          <p className="text-xs text-muted-foreground">
            Kliknij ikonę kłódki w pasku adresu, przejdź do Uprawnień i ustaw
            Powiadomienia na Zezwól.
          </p>

          <div className="flex justify-end gap-2">
            <Button variant="outline" onClick={() => setOpen(false)}>
              Zamknij
            </Button>
            <Button
              onClick={() => {
                void requestPermission();
              }}
            >
              Spróbuj ponownie
            </Button>
          </div>

        </DialogContent>
      </Dialog>
    </>
  );
}
