import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import type { PostDraftInput } from "@/Api/service/editor.service";

const postSchema = z.object({
  title: z.string().min(5),
  summary: z.string().min(10),
  content: z.string().min(20),
  categoryId: z.string().min(1),
  severity: z.enum(["low", "medium", "high", "critical"]),
  location: z.string().min(2),
  lat: z.coerce.number(),
  lng: z.coerce.number(),
  imageUrl: z.string().optional(),
  isBreaking: z.boolean().optional(),
  isLive: z.boolean().optional(),
  submissionId: z.string().optional(),
  localitySlugs: z.array(z.string()).optional(),
});

type PostFormValues = z.infer<typeof postSchema>;

interface Props {
  defaultValues: PostDraftInput;
  categories: { id: string; label: string }[];
  localities?: { slug: string; label: string }[];
  onSubmit: (data: PostDraftInput) => Promise<void>;
  isSubmitting?: boolean;
}

export function PostEditorForm({
  defaultValues,
  categories,
  localities = [],
  onSubmit,
  isSubmitting,
}: Props) {
  const form = useForm<PostFormValues>({
    resolver: zodResolver(postSchema),
    defaultValues: {
      ...defaultValues,
      isBreaking: defaultValues.isBreaking ?? false,
      isLive: defaultValues.isLive ?? false,
    },
  });

  return (
    <form
      onSubmit={form.handleSubmit((values) => onSubmit(values))}
      className="space-y-6 max-w-3xl"
    >
      <div className="space-y-2">
        <Label htmlFor="title">Tytuł</Label>
        <Input id="title" {...form.register("title")} />
      </div>

      <div className="space-y-2">
        <Label htmlFor="summary">Lead / podsumowanie</Label>
        <Textarea id="summary" rows={3} {...form.register("summary")} />
      </div>

      <div className="space-y-2">
        <Label htmlFor="content">Treść artykułu</Label>
        <Textarea id="content" rows={12} {...form.register("content")} />
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div className="space-y-2">
          <Label>Kategoria</Label>
          <Select
            value={form.watch("categoryId")}
            onValueChange={(v) => form.setValue("categoryId", v)}
          >
            <SelectTrigger>
              <SelectValue placeholder="Wybierz kategorię" />
            </SelectTrigger>
            <SelectContent>
              {categories
                .filter((c) => c.id !== "all")
                .map((c) => (
                  <SelectItem key={c.id} value={c.id}>
                    {c.label}
                  </SelectItem>
                ))}
            </SelectContent>
          </Select>
        </div>

        <div className="space-y-2">
          <Label>Powaga</Label>
          <Select
            value={form.watch("severity")}
            onValueChange={(v) =>
              form.setValue("severity", v as PostFormValues["severity"])
            }
          >
            <SelectTrigger>
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="low">Niska</SelectItem>
              <SelectItem value="medium">Średnia</SelectItem>
              <SelectItem value="high">Wysoka</SelectItem>
              <SelectItem value="critical">Krytyczna</SelectItem>
            </SelectContent>
          </Select>
        </div>
      </div>

      <div className="space-y-2">
        <Label htmlFor="location">Lokalizacja</Label>
        <Input id="location" {...form.register("location")} />
      </div>

      {localities.length > 0 && (
        <div className="space-y-2 rounded-xl border bg-muted/20 p-4">
          <Label>Przypisz do rejonu / miejscowości</Label>
          <p className="text-xs text-muted-foreground">
            Wybrane rejony decydują o filtrach lokalnych i widoczności artykułu na mapie na żywo.
          </p>
          <div className="grid grid-cols-2 gap-2 md:grid-cols-3">
            {localities.map((locality) => {
              const selected = form.watch("localitySlugs") ?? [];
              return (
                <label key={locality.slug} className="flex items-center gap-2 text-sm">
                  <input
                    type="checkbox"
                    checked={selected.includes(locality.slug)}
                    onChange={(event) => {
                      const next = event.target.checked
                        ? [...selected, locality.slug]
                        : selected.filter((slug) => slug !== locality.slug);
                      form.setValue("localitySlugs", next);
                    }}
                  />
                  {locality.label}
                </label>
              );
            })}
          </div>
        </div>
      )}

      <div className="grid grid-cols-2 gap-4">
        <div className="space-y-2">
          <Label htmlFor="lat">Szerokość geogr.</Label>
          <Input id="lat" type="number" step="any" {...form.register("lat")} />
        </div>
        <div className="space-y-2">
          <Label htmlFor="lng">Długość geogr.</Label>
          <Input id="lng" type="number" step="any" {...form.register("lng")} />
        </div>
      </div>

      <div className="space-y-2">
        <Label htmlFor="imageUrl">URL zdjęcia</Label>
        <Input id="imageUrl" {...form.register("imageUrl")} />
      </div>

      <div className="flex gap-4">
        <label className="flex items-center gap-2 text-sm">
          <input type="checkbox" {...form.register("isBreaking")} />
          Pilne
        </label>
        <label className="flex items-center gap-2 text-sm">
          <input type="checkbox" {...form.register("isLive")} />
          Na żywo
        </label>
      </div>

      <Button type="submit" disabled={isSubmitting} size="lg">
        {isSubmitting ? "Publikowanie…" : "Opublikuj post"}
      </Button>
    </form>
  );
}
