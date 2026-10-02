import { useAuth } from "@/contexts/AuthContext";
import { Card, CardContent } from "@/components/ui/card";
import pl from "@/i18n/pl";

export default function UserAccountPage() {
  const { user } = useAuth();

  return (
    <div className="space-y-8 max-w-lg">
      <div>
        <h1 className="text-3xl font-black">Moje konto</h1>
        <p className="text-muted-foreground mt-2">Dane logowania i kontaktowe powiązane z zgłoszeniami.</p>
      </div>

      <Card>
        <CardContent className="p-6 space-y-4 text-sm">
          <div>
            <p className="text-muted-foreground text-xs uppercase font-bold tracking-wide">Imię i nazwisko</p>
            <p className="font-semibold text-lg">{user?.name ?? "—"}</p>
          </div>
          <div>
            <p className="text-muted-foreground text-xs uppercase font-bold tracking-wide">E-mail</p>
            <p className="font-semibold">{user?.email ?? "—"}</p>
          </div>
          <div>
            <p className="text-muted-foreground text-xs uppercase font-bold tracking-wide">Rola</p>
            <p className="font-semibold">{user?.role === "editor" ? "Redaktor" : "Użytkownik"}</p>
          </div>
        </CardContent>
      </Card>

      <p className="text-xs text-muted-foreground">
        Zmiana hasła i danych profilu — wkrótce. W razie pytań: redakcja@112bilgoraj.pl
      </p>
      <p className="text-sm">{pl.cms.logout} — przycisk w menu bocznym.</p>
    </div>
  );
}
