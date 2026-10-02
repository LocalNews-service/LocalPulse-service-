import { useForm } from "react-hook-form";
import { useNavigate } from "react-router-dom";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Label } from "@/components/ui/label";
import { useAuth } from "@/contexts/AuthContext";
import { createClassified } from "@/Api/service/classifieds.service";

const CATEGORIES = ["Motoryzacja", "Nieruchomości", "Praca", "Usługi", "Dom i ogród", "Pozostałe"];

export default function UserClassifiedsNewPage() {
  const navigate = useNavigate();
  const { getToken } = useAuth();
  const { register, handleSubmit, formState: { isSubmitting } } = useForm({
    defaultValues: {
      title: "",
      description: "",
      category: CATEGORIES[0],
      price: "",
      location: "Biłgoraj",
      contactPhone: "",
      contactEmail: "",
    },
  });

  const onSubmit = async (values: {
    title: string;
    description: string;
    category: string;
    price: string;
    location: string;
    contactPhone: string;
    contactEmail: string;
  }) => {
    try {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      await createClassified(token, {
        ...values,
        price: values.price || undefined,
        contactPhone: values.contactPhone || undefined,
        contactEmail: values.contactEmail || undefined,
      });
      toast.success("Ogłoszenie wysłane do moderacji.");
      navigate("/user/classifieds");
    } catch (e) {
      toast.error(e instanceof Error ? e.message : "Błąd zapisu");
    }
  };

  return (
    <div className="space-y-8 max-w-xl">
      <h1 className="text-3xl font-black">Dodaj ogłoszenie</h1>
      <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
        <div>
          <Label>Tytuł</Label>
          <Input {...register("title", { required: true, minLength: 5 })} />
        </div>
        <div>
          <Label>Kategoria</Label>
          <select className="w-full border rounded-md h-10 px-3 text-sm" {...register("category")}>
            {CATEGORIES.map((c) => (
              <option key={c} value={c}>{c}</option>
            ))}
          </select>
        </div>
        <div>
          <Label>Opis</Label>
          <Textarea rows={6} {...register("description", { required: true, minLength: 20 })} />
        </div>
        <div>
          <Label>Cena (opcjonalnie)</Label>
          <Input {...register("price")} placeholder="np. 500 zł" />
        </div>
        <div>
          <Label>Miejscowość</Label>
          <Input {...register("location", { required: true })} />
        </div>
        <div>
          <Label>Telefon</Label>
          <Input {...register("contactPhone")} />
        </div>
        <div>
          <Label>E-mail</Label>
          <Input type="email" {...register("contactEmail")} />
        </div>
        <Button type="submit" disabled={isSubmitting}>
          {isSubmitting ? "Wysyłanie…" : "Wyślij do moderacji"}
        </Button>
      </form>
    </div>
  );
}
