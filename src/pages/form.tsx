import { Link, useSearchParams } from "react-router-dom";

import LoginForm from "@/components/auth/templates/login-component";
import RegisterForm from "@/components/auth/templates/register-template";
import AuthToggle from "@/components/ui/AuthToggleSlider";
export default function Form() {
  const [searchParams, setSearchParams] = useSearchParams();

  const mode =
    searchParams.get("mode") === "register" ? "register" : "login";

  const handleModeChange = (value: "login" | "register") => {
    const next = new URLSearchParams(searchParams);
    next.set("mode", value);
    setSearchParams(next);
  };

  return (
      <main className="min-h-screen bg-background">
        <div className="grid min-h-screen lg:grid-cols-2">
          <div className="relative hidden lg:block">
            <img
              src="/assets/bilgo.jpg"
              alt="Biłgoraj"
              className="h-full w-full object-cover brightness-75"
            />
            <div className="absolute inset-0 bg-primary/50 mix-blend-multiply" />
            <div className="absolute inset-0 bg-gradient-to-t from-primary/80 via-primary/30 to-transparent" />
            <div className="absolute bottom-12 left-12">
              <Link to="/" className="flex items-center gap-3">
                <div className="h-10 w-10 rounded-full bg-primary ring-2 ring-white/30" />
                <span className="text-3xl font-black tracking-tight text-white">
                  Biłgo<span className="text-sky-200">rajska</span>
                </span>
              </Link>
              <p className="mt-4 max-w-md text-lg text-zinc-200">
                Lokalne wiadomości, wydarzenia i społeczność w jednym miejscu.
              </p>
            </div>
          </div>

          <div className="flex items-center justify-center p-6">
            <div className="w-full max-w-md">
              <AuthToggle mode={mode} onChange={handleModeChange} />
              <div className="mt-4">
                {mode === "login" ? <LoginForm /> : <RegisterForm />}
              </div>
            </div>
          </div>
        </div>
      </main>
  );
}
