import { useEffect, useMemo, useState } from "react";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Label } from "@/components/ui/label";
import { useAuth } from "@/contexts/AuthContext";
import {
  fetchEditorSitePages,
  fetchEditorSitePage,
  saveEditorSitePage,
} from "@/Api/service/sitePages.service";
import { toast } from "sonner";
import { ExternalLink, Plus } from "lucide-react";
import { Link } from "react-router-dom";

const DEFAULT_SLUGS = [
  "o-nas",
  "redakcja",
  "reklama",
  "kontakt",
  "polityka-prywatnosci",
  "regulamin",
  "wydarzenia",
  "ogloszenia",
  "katalog-firm",
];

function slugify(value: string) {
  return value
    .toLowerCase()
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "")
    .replace(/ł/g, "l")
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "")
    .slice(0, 80);
}

export default function EditorSitePagesPage() {
  const { getToken } = useAuth();
  const queryClient = useQueryClient();
  const [selected, setSelected] = useState(DEFAULT_SLUGS[0]);
  const [newSlug, setNewSlug] = useState("");

  const { data: pages = [] } = useQuery({
    queryKey: ["editor-site-pages"],
    queryFn: async () => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return fetchEditorSitePages(token);
    },
  });

  const slugs = useMemo(
    () => Array.from(new Set([...DEFAULT_SLUGS, ...pages.map((page) => page.slug)])).sort(),
    [pages]
  );

  const { data: page, isLoading } = useQuery({
    queryKey: ["editor-site-page", selected],
    queryFn: async () => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return fetchEditorSitePage(token, selected).catch(() => null);
    },
  });

  const [form, setForm] = useState({
    title: "",
    description: "",
    body: "",
    isPublished: true,
  });

  useEffect(() => {
    if (!page) {
      setForm({ title: selected, description: "", body: "", isPublished: true });
      return;
    }
    setForm({
      title: page.title,
      description: page.description,
      body: page.sections?.[0]?.paragraphs?.join("\n\n") ?? "",
      isPublished: page.isPublished,
    });
  }, [page, selected]);

  const save = useMutation({
    mutationFn: async () => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return saveEditorSitePage(token, selected, {
        title: form.title,
        description: form.description,
        sections: [{ paragraphs: form.body.split("\n\n").filter(Boolean) }],
        isPublished: form.isPublished,
      });
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["editor-site-pages"] });
      queryClient.invalidateQueries({ queryKey: ["editor-site-page", selected] });
      toast.success("Strona zapisana.");
    },
    onError: (err: Error) => toast.error(err.message),
  });

  return (
    <div className="space-y-6 max-w-4xl">
      <div>
        <h1 className="text-3xl font-black">Wszystkie strony statyczne</h1>
        <p className="text-muted-foreground">
          Edytuj treść podstron ze stopki, sekcji informacyjnych i dowolnych nowych stron statycznych.
        </p>
      </div>

      <div className="rounded-xl border bg-card p-4">
        <Label>Dodaj / wybierz nową stronę po slugu</Label>
        <div className="mt-2 flex gap-2">
          <Input value={newSlug} onChange={(event) => setNewSlug(slugify(event.target.value))} placeholder="np. pomoc-dla-mieszkancow" />
          <Button type="button" onClick={() => { if (newSlug) { setSelected(newSlug); setNewSlug(""); } }}>
            <Plus className="mr-2 h-4 w-4" /> Edytuj
          </Button>
        </div>
      </div>

      <div className="flex flex-wrap gap-2">
        {slugs.map((slug) => (
          <Button key={slug} variant={selected === slug ? "default" : "outline"} size="sm" onClick={() => setSelected(slug)}>
            {pages.find((p) => p.slug === slug)?.title ?? slug}
          </Button>
        ))}
      </div>

      {isLoading ? (
        <p>Ładowanie…</p>
      ) : (
        <form
          className="space-y-4 border rounded-xl p-6 bg-card"
          onSubmit={(e) => {
            e.preventDefault();
            save.mutate();
          }}
        >
          <div className="flex justify-between items-center">
            <Label>Slug: {selected}</Label>
            <Link to={`/${selected}`} target="_blank" className="text-sm text-primary flex items-center gap-1 hover:underline">
              Podgląd <ExternalLink className="h-3 w-3" />
            </Link>
          </div>
          <div>
            <Label>Tytuł</Label>
            <Input value={form.title} onChange={(e) => setForm((f) => ({ ...f, title: e.target.value }))} />
          </div>
          <div>
            <Label>Opis (SEO)</Label>
            <Input value={form.description} onChange={(e) => setForm((f) => ({ ...f, description: e.target.value }))} />
          </div>
          <div>
            <Label>Treść (akapity oddziel podwójnym enterem)</Label>
            <Textarea rows={14} value={form.body} onChange={(e) => setForm((f) => ({ ...f, body: e.target.value }))} />
          </div>
          <label className="flex items-center gap-2 text-sm">
            <input type="checkbox" checked={form.isPublished} onChange={(e) => setForm((f) => ({ ...f, isPublished: e.target.checked }))} />
            Opublikowana
          </label>
          <Button type="submit" disabled={save.isPending}>{save.isPending ? "Zapisywanie…" : "Zapisz stronę"}</Button>
        </form>
      )}
    </div>
  );
}
