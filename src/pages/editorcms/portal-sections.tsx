import { useEffect, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { useAuth } from "@/contexts/AuthContext";
import {
  createPortalBlock,
  deletePortalBlock,
  fetchEditorNotificationConfig,
  fetchEditorPortalBlocks,
  updateEditorNotificationConfig,
  updatePortalBlock,
  type PortalBlockDto,
} from "@/Api/service/portal.service";
import { toast } from "sonner";

const BLOCK_TYPES = [
  { value: "nav_link", label: "Link nawigacji" },
  { value: "widget_weather", label: "Widget pogody" },
  { value: "widget_most_read", label: "Najczęściej czytane" },
  { value: "widget_events", label: "Kalendarz imprez" },
  { value: "widget_poll", label: "Sonda" },
  { value: "ad_banner", label: "Reklama" },
  { value: "magazine_cover", label: "Okładka tygodnika" },
];

export default function EditorPortalPage() {
  const { getToken } = useAuth();
  const queryClient = useQueryClient();
  const [newBlock, setNewBlock] = useState({
    position: "left" as "left" | "right",
    type: "nav_link",
    label: "",
    href: "",
    title: "",
    sortOrder: 0,
  });

  const { data: blocks = [] } = useQuery({
    queryKey: ["editor-portal-blocks"],
    queryFn: async () => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return fetchEditorPortalBlocks(token);
    },
  });

  const { data: notifConfig } = useQuery({
    queryKey: ["editor-notification-config"],
    queryFn: async () => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return fetchEditorNotificationConfig(token);
    },
  });

  const [notifForm, setNotifForm] = useState({
    title: "",
    subtitle: "",
    instructionImageUrl: "",
    fabEnabled: true,
  });

  useEffect(() => {
    if (notifConfig) {
      setNotifForm({
        title: notifConfig.title,
        subtitle: notifConfig.subtitle,
        instructionImageUrl: notifConfig.instructionImageUrl ?? "",
        fabEnabled: notifConfig.fabEnabled,
      });
    }
  }, [notifConfig]);

  const invalidate = () => {
    queryClient.invalidateQueries({ queryKey: ["editor-portal-blocks"] });
    queryClient.invalidateQueries({ queryKey: ["portal-blocks"] });
  };

  const addBlock = useMutation({
    mutationFn: async () => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return createPortalBlock(token, {
        position: newBlock.position,
        type: newBlock.type,
        label: newBlock.label,
        href: newBlock.href || null,
        title: newBlock.title || null,
        iconKey: null,
        payload: null,
        sortOrder: newBlock.sortOrder,
      });
    },
    onSuccess: () => {
      invalidate();
      toast.success("Sekcja dodana.");
      setNewBlock((b) => ({ ...b, label: "", href: "", title: "" }));
    },
    onError: (e: Error) => toast.error(e.message),
  });

  const toggleActive = useMutation({
    mutationFn: async (block: PortalBlockDto) => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return updatePortalBlock(token, block.id, { isActive: !block.isActive });
    },
    onSuccess: invalidate,
  });

  const removeBlock = useMutation({
    mutationFn: async (id: string) => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return deletePortalBlock(token, id);
    },
    onSuccess: () => {
      invalidate();
      toast.success("Usunięto.");
    },
  });

  const saveNotif = useMutation({
    mutationFn: async () => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return updateEditorNotificationConfig(token, {
        title: notifForm.title || notifConfig?.title,
        subtitle: notifForm.subtitle || notifConfig?.subtitle,
        instructionImageUrl: notifForm.instructionImageUrl || null,
        fabEnabled: notifForm.fabEnabled,
      });
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["notification-config"] });
      toast.success("Ustawienia powiadomień zapisane.");
    },
    onError: (e: Error) => toast.error(e.message),
  });

  const displayNotif = notifConfig
    ? {
        title: notifForm.title || notifConfig.title,
        subtitle: notifForm.subtitle || notifConfig.subtitle,
        instructionImageUrl:
          notifForm.instructionImageUrl || notifConfig.instructionImageUrl || "",
        fabEnabled: notifForm.fabEnabled,
      }
    : notifForm;

  return (
    <div className="space-y-10 max-w-3xl">
      <div>
        <h1 className="text-3xl font-black mb-2">Sekcje portalu</h1>
        <p className="text-sm text-muted-foreground">
          Zarządzaj elementami wyświetlanymi na stronie /sekcje (menu boczne, widgety,
          reklamy).
        </p>
      </div>

      <section className="space-y-4 border rounded-xl p-4">
        <h2 className="font-bold">Dodaj sekcję</h2>
        <div className="grid gap-3 sm:grid-cols-2">
          <div>
            <Label>Pozycja</Label>
            <select
              className="w-full border rounded-md h-10 px-3 text-sm mt-1"
              value={newBlock.position}
              onChange={(e) =>
                setNewBlock((b) => ({
                  ...b,
                  position: e.target.value as "left" | "right",
                }))
              }
            >
              <option value="left">Lewa (nawigacja)</option>
              <option value="right">Prawa (widgety)</option>
            </select>
          </div>
          <div>
            <Label>Typ</Label>
            <select
              className="w-full border rounded-md h-10 px-3 text-sm mt-1"
              value={newBlock.type}
              onChange={(e) => setNewBlock((b) => ({ ...b, type: e.target.value }))}
            >
              {BLOCK_TYPES.map((t) => (
                <option key={t.value} value={t.value}>
                  {t.label}
                </option>
              ))}
            </select>
          </div>
          <div>
            <Label>Etykieta</Label>
            <Input
              value={newBlock.label}
              onChange={(e) => setNewBlock((b) => ({ ...b, label: e.target.value }))}
            />
          </div>
          <div>
            <Label>Link (opcjonalnie)</Label>
            <Input
              value={newBlock.href}
              onChange={(e) => setNewBlock((b) => ({ ...b, href: e.target.value }))}
            />
          </div>
        </div>
        <Button
          onClick={() => addBlock.mutate()}
          disabled={!newBlock.label.trim() || addBlock.isPending}
        >
          Dodaj
        </Button>
      </section>

      <section className="space-y-3">
        <h2 className="font-bold">Istniejące sekcje ({blocks.length})</h2>
        {blocks.map((block) => (
          <div
            key={block.id}
            className="flex flex-wrap items-center justify-between gap-2 border rounded-lg p-3 text-sm"
          >
            <div>
              <span className="font-semibold">{block.label}</span>
              <span className="text-muted-foreground ml-2">
                {block.position} · {block.type}
                {!block.isActive && " · ukryta"}
              </span>
            </div>
            <div className="flex gap-2">
              <Button
                size="sm"
                variant="outline"
                onClick={() => toggleActive.mutate(block)}
              >
                {block.isActive ? "Ukryj" : "Pokaż"}
              </Button>
              <Button
                size="sm"
                variant="destructive"
                onClick={() => removeBlock.mutate(block.id)}
              >
                Usuń
              </Button>
            </div>
          </div>
        ))}
      </section>

      <section className="space-y-4 border rounded-xl p-4">
        <h2 className="font-bold">Prompt powiadomień (dzwonek)</h2>
        <div className="space-y-2">
          <Label>Tytuł</Label>
          <Input
            value={displayNotif.title}
            onChange={(e) => setNotifForm((f) => ({ ...f, title: e.target.value }))}
          />
        </div>
        <div className="space-y-2">
          <Label>Podtytuł</Label>
          <Textarea
            rows={2}
            value={displayNotif.subtitle}
            onChange={(e) => setNotifForm((f) => ({ ...f, subtitle: e.target.value }))}
          />
        </div>
        <div className="space-y-2">
          <Label>URL obrazka instrukcji</Label>
          <Input
            value={displayNotif.instructionImageUrl}
            onChange={(e) =>
              setNotifForm((f) => ({ ...f, instructionImageUrl: e.target.value }))
            }
          />
        </div>
        <label className="flex items-center gap-2 text-sm">
          <input
            type="checkbox"
            checked={displayNotif.fabEnabled}
            onChange={(e) =>
              setNotifForm((f) => ({ ...f, fabEnabled: e.target.checked }))
            }
          />
          Pokaż przycisk dzwonka na stronie
        </label>
        <Button onClick={() => saveNotif.mutate()} disabled={saveNotif.isPending}>
          Zapisz powiadomienia
        </Button>
      </section>
    </div>
  );
}
