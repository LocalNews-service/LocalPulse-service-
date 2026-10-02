import { useForm } from "react-hook-form";
import { useNavigate } from "react-router-dom";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Label } from "@/components/ui/label";
import { useAuth } from "@/contexts/AuthContext";
import { createBusiness } from "@/Api/service/business.service";

const CATEGORIES = ["Gastronomia", "Budowlanka", "Medycyna", "Handel", "Usługi", "Inne"];

export default function UserBusinessNewPage() {
  const navigate = useNavigate();
  const { getToken } = useAuth();
  const { register, handleSubmit, formState: { isSubmitting } } = useForm({
    defaultValues: {
      name: "",
      description: "",
      category: CATEGORIES[0],
      address: "",
      phone: "",
      email: "",
      website: "",
    },
  });

  const onSubmit = async (values: {
    name: string;
    description: string;
    category: string;
    address: string;
    phone: string;
    email: string;
    website: string;
  }) => {
    try {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      await createBusiness(token, {
        ...values,
        phone: values.phone || undefined,
        email: values.email || undefined,
        website: values.website || undefined,
      });
      toast.success("Firma wysłana do moderacji.");
      navigate("/user/business");
    } catch (e) {
      toast.error(e instanceof Error ? e.message : "Błąd zapisu");
    }
  };

  return (
    <div className="space-y-8 max-w-xl">
      <h1 className="text-3xl font-black">Dodaj firmę do katalogu</h1>
      <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
        <div>
          <Label>Nazwa firmy</Label>
          <Input {...register("name", { required: true, minLength: 2 })} />
        </div>
        <div>
          <Label>Branża</Label>
          <select className="w-full border rounded-md h-10 px-3 text-sm" {...register("category")}>
            {CATEGORIES.map((c) => (
              <option key={c} value={c}>{c}</option>
            ))}
          </select>
        </div>
        <div>
          <Label>Opis</Label>
          <Textarea rows={5} {...register("description", { required: true, minLength: 20 })} />
        </div>
        <div>
          <Label>Adres</Label>
          <Input {...register("address", { required: true })} />
        </div>
        <div>
          <Label>Telefon</Label>
          <Input {...register("phone")} />
        </div>
        <div>
          <Label>E-mail</Label>
          <Input type="email" {...register("email")} />
        </div>
        <div>
          <Label>Strona WWW</Label>
          <Input {...register("website")} placeholder="https://..." />
        </div>
        <Button type="submit" disabled={isSubmitting}>
          {isSubmitting ? "Wysyłanie…" : "Wyślij do moderacji"}
        </Button>
      </form>
    </div>
  );
}
