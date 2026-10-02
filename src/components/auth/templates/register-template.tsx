import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { useNavigate, useSearchParams } from "react-router-dom";
import { toast } from "sonner";

import Input from "../common/Input";
import Button from "../common/Button";
import Checkbox from "../common/Checkbox";

import {
  RegisterSchema,
  RegisterFormData,
} from "@/lib/validate/register.schema";

import { AuthApiError, registerUser } from "@/Api/service/auth.service";
import { useAuth } from "@/contexts/AuthContext";
import { getLoginUrl, getPostLoginPath } from "@/middleware/authRedirects";
import { useRecaptcha } from "@/hooks/useRecaptcha";
import { isRecaptchaEnabled } from "@/config/recaptcha";

export default function RegisterForm() {
  const { getToken } = useRecaptcha();
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const { setSession } = useAuth();
  const redirect = searchParams.get("redirect");

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
    setError,
  } = useForm<RegisterFormData>({
    resolver: zodResolver(RegisterSchema),
    mode: "onBlur",
  });

  const onSubmit = async (data: RegisterFormData) => {
    try {
      const recaptchaToken = await getToken("register");
      const result = await registerUser(data, { recaptchaToken });

      if ("token" in result && result.token) {
        setSession(result);
        toast.success("Konto utworzone. Witaj w panelu!");
        navigate(getPostLoginPath("user", redirect), { replace: true });
        return;
      }

      toast.success(result.message);
      navigate(
        getLoginUrl({
          mode: "login",
          redirect: redirect ?? undefined,
        }),
        { replace: true }
      );
    } catch (error) {
      if (error instanceof AuthApiError) {
        if (error.details?.length) {
          for (const detail of error.details) {
            setError(detail.field as keyof RegisterFormData, {
              message: detail.message,
            });
          }
        }
        toast.error(error.message);
        return;
      }
      toast.error("Nie udało się utworzyć konta.");
      console.error(error);
    }
  };

  return (
    <form
      onSubmit={handleSubmit(onSubmit)}
      className="w-full max-w-md flex flex-col gap-4 rounded-xl border border-primary/10 bg-card px-10 pt-12 pb-6 shadow-lg"
    >
      <div className="flex flex-col items-center gap-2">
        <h1 className="text-xl font-bold text-foreground">Utwórz konto</h1>

        <p className="text-center text-sm text-muted-foreground">
          Załóż konto i zacznij korzystać z panelu użytkownika.
        </p>
      </div>

      <Input
        id="name"
        label="Imię i nazwisko"
        autoComplete="name"
        placeholder="Jan Kowalski"
        error={errors.name?.message}
        {...register("name")}
      />

      <Input
        id="email"
        type="email"
        label="Email"
        autoComplete="email"
        placeholder="jan@example.com"
        error={errors.email?.message}
        {...register("email")}
      />

      <Input
        id="password"
        type="password"
        label="Hasło"
        autoComplete="new-password"
        placeholder="Silne hasło (min. 12 znaków)"
        error={errors.password?.message}
        {...register("password")}
      />

      <Input
        id="confirmPassword"
        type="password"
        label="Potwierdź hasło"
        autoComplete="new-password"
        placeholder="Powtórz hasło"
        error={errors.confirmPassword?.message}
        {...register("confirmPassword")}
      />

      <Checkbox
        label="Akceptuję regulamin i warunki"
        error={errors.acceptTerms?.message}
        {...register("acceptTerms")}
      />

      <Button type="submit" disabled={isSubmitting}>
        {isSubmitting ? "Tworzenie konta..." : "Utwórz konto"}
      </Button>

      {isRecaptchaEnabled && (
        <p className="text-center text-[10px] text-muted-foreground">
          Chronione przez reCAPTCHA Google.
        </p>
      )}
    </form>
  );
}
