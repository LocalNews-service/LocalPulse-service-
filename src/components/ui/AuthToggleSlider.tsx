import pl from "@/i18n/pl";

type Mode = "login" | "register";

interface Props {
  mode: Mode;
  onChange: (mode: Mode) => void;
}

export default function AuthToggle({ mode, onChange }: Props) {
  return (
    <div className="flex rounded-xl bg-muted p-1">
      <button
        type="button"
        onClick={() => onChange("login")}
        className={`flex-1 rounded-lg py-2 text-sm font-semibold transition-colors ${
          mode === "login"
            ? "bg-primary text-primary-foreground shadow-sm"
            : "text-muted-foreground hover:text-foreground"
        }`}
      >
        {pl.auth.login}
      </button>
      <button
        type="button"
        onClick={() => onChange("register")}
        className={`flex-1 rounded-lg py-2 text-sm font-semibold transition-colors ${
          mode === "register"
            ? "bg-primary text-primary-foreground shadow-sm"
            : "text-muted-foreground hover:text-foreground"
        }`}
      >
        {pl.auth.register}
      </button>
    </div>
  );
}
