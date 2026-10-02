import { useEffect } from "react";
import { useForm } from "react-hook-form";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Label } from "@/components/ui/label";
import { useAuth } from "@/contexts/AuthContext";
import {
  fetchCategories,
  fetchEditorSettings,
  updateEditorSettings,
} from "@/Api/service/editor.service";
import { toast } from "sonner";

export default function EditorSettingsPage() {
  const { getToken } = useAuth();
  const queryClient = useQueryClient();

  const { data: settings } = useQuery({
    queryKey: ["editor-settings"],
    queryFn: async () => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return fetchEditorSettings(token);
    },
  });

  const { data: categories = [] } = useQuery({
    queryKey: ["categories"],
    queryFn: fetchCategories,
  });

  const form = useForm({
    defaultValues: {
      displayName: "",
      notifyOnSubmission: true,
      defaultCategoryId: "",
      emailSignature: "",
    },
  });

  useEffect(() => {
    if (settings) {
      form.reset({
        displayName: settings.displayName ?? "",
        notifyOnSubmission: settings.notifyOnSubmission,
        defaultCategoryId: settings.defaultCategoryId ?? "",
        emailSignature: settings.emailSignature ?? "",
      });
    }
  }, [settings, form]);

  const save = useMutation({
    mutationFn: async (values: {
      displayName: string;
      notifyOnSubmission: boolean;
      defaultCategoryId: string;
      emailSignature: string;
    }) => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return updateEditorSettings(token, values);
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["editor-settings"] });
      toast.success("Ustawienia zapisane.");
    },
    onError: (err: Error) => toast.error(err.message),
  });

  return (
    <div className="space-y-6 max-w-xl">
      <h1 className="text-3xl font-black">Ustawienia redaktora</h1>

      <form
        onSubmit={form.handleSubmit((values) => save.mutate(values))}
        className="space-y-4"
      >
        <div className="space-y-2">
          <Label htmlFor="displayName">Wyświetlana nazwa</Label>
          <Input id="displayName" {...form.register("displayName")} />
        </div>

        <div className="space-y-2">
          <Label htmlFor="defaultCategoryId">Domyślna kategoria postów</Label>
          <select
            id="defaultCategoryId"
            className="w-full border rounded-md h-10 px-3 text-sm"
            {...form.register("defaultCategoryId")}
          >
            <option value="">— wybierz —</option>
            {categories
              .filter((c) => c.id !== "all")
              .map((c) => (
                <option key={c.id} value={c.id}>
                  {c.label}
                </option>
              ))}
          </select>
        </div>

        <label className="flex items-center gap-2 text-sm">
          <input type="checkbox" {...form.register("notifyOnSubmission")} />
          Powiadamiaj o nowych zgłoszeniach
        </label>

        <div className="space-y-2">
          <Label htmlFor="emailSignature">Podpis w wiadomościach</Label>
          <Textarea id="emailSignature" rows={4} {...form.register("emailSignature")} />
        </div>

        <Button type="submit" disabled={save.isPending}>
          {save.isPending ? "Zapisywanie…" : "Zapisz ustawienia"}
        </Button>
      </form>
    </div>
  );
}
