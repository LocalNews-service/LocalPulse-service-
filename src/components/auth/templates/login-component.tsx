import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { useLocation, useNavigate, useSearchParams } from "react-router-dom";
import { toast } from "sonner";

import Input from "../common/Input";
import Button from "../common/Button";

import { LoginSchema, LoginFormData } from "@/lib/validate/auth.schema";
import { AuthApiError, loginUser } from "@/Api/service/auth.service";
import { useAuth } from "@/contexts/AuthContext";
import { getPostLoginPath } from "@/middleware/authRedirects";
import { useRecaptcha } from "@/hooks/useRecaptcha";
import { isRecaptchaEnabled } from "@/config/recaptcha";

export default function LoginForm() {
  const { getToken } = useRecaptcha();
  const navigate = useNavigate();
  const location = useLocation();
  const [searchParams] = useSearchParams();
  const isEditorLogin = searchParams.get("editor") === "1" || location.pathname === "/red";
  const { setSession } = useAuth();

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<LoginFormData>({
    resolver: zodResolver(LoginSchema),
    mode: "onBlur",
  });

  const onSubmit = async (data: LoginFormData) => {
    try {
      const recaptchaToken = await getToken("login");
      const session = await loginUser({
        ...data,
        role: isEditorLogin ? "editor" : "user",
        recaptchaToken,
      });
      setSession(session);
      const role = session.user.role === "editor" ? "editor" : "user";
      navigate(getPostLoginPath(role, searchParams.get("redirect")), {
        replace: true,
      });
    } catch (error) {
      if (error instanceof AuthApiError) {
        toast.error(error.message);
      } else {
        toast.error("Nie udało się zalogować. Spróbuj ponownie.");
      }
      console.error(error);
    }
  };

  return (
    <form
      onSubmit={handleSubmit(onSubmit)}
      className="w-full max-w-md flex flex-col gap-4 rounded-xl border border-primary/10 bg-card px-10 pt-12 pb-6 shadow-lg"
    >
      <div className="flex flex-col items-center gap-2">
        <h1 className="text-xl font-bold text-foreground">
          {isEditorLogin ? "Logowanie redaktora" : "Zaloguj się do konta"}
        </h1>
        <p className="max-w-[80%] text-center text-xs leading-5 text-muted-foreground">
          {isEditorLogin
            ? "Panel redakcji — weryfikacja zgłoszeń i publikacja postów."
            : "Uzyskaj dostęp do panelu użytkownika i zgłoszeń."}
        </p>
      </div>

      <Input
        label="Email"
        id="email"
        type="email"
        autoComplete="email"
        placeholder="jan@example.com"
        error={errors.email?.message}
        {...register("email")}
      />

      <Input
        label="Hasło"
        id="password"
        type="password"
        autoComplete="current-password"
        placeholder="Hasło"
        error={errors.password?.message}
        {...register("password")}
      />

      <Button type="submit" disabled={isSubmitting}>
        {isSubmitting ? "Logowanie..." : "Zaloguj się"}
      </Button>

      {isRecaptchaEnabled && (
        <p className="text-center text-[10px] text-muted-foreground">
          Chronione przez reCAPTCHA Google.{" "}
          <a
            href="https://policies.google.com/privacy"
            className="underline"
            target="_blank"
            rel="noreferrer"
          >
            Prywatność
          </a>{" "}
          ·{" "}
          <a
            href="https://policies.google.com/terms"
            className="underline"
            target="_blank"
            rel="noreferrer"
          >
            Warunki
          </a>
        </p>
      )}

      <p className="text-center text-xs text-muted-foreground">
        Nie masz konta? Przełącz na zakładkę Rejestracja powyżej.
      </p>
    </form>
  );
}
