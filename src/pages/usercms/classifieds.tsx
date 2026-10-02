import { Link } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { Card, CardContent } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { StatusBadge } from "@/components/UserDashboard/StatusBadge";
import { useAuth } from "@/contexts/AuthContext";
import { fetchMyClassifieds } from "@/Api/service/classifieds.service";
import type { SubmissionStatus } from "@/lib/temporary-mock/mock";
import pl from "@/i18n/pl";

export default function UserClassifiedsPage() {
  const { getToken } = useAuth();

  const { data: items = [], isLoading } = useQuery({
    queryKey: ["my-classifieds"],
    queryFn: async () => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return fetchMyClassifieds(token);
    },
  });

  return (
    <div className="space-y-8">
      <div className="flex flex-wrap justify-between gap-4 items-start">
        <div>
          <h1 className="text-3xl md:text-5xl font-black tracking-tight">Moje ogłoszenia</h1>
          <p className="text-muted-foreground text-lg mt-2">
            Dodawaj ogłoszenia — po zatwierdzeniu redakcji pojawią się na stronie publicznej.
          </p>
        </div>
        <Button asChild>
          <Link to="/user/classifieds/new">Dodaj ogłoszenie</Link>
        </Button>
      </div>

      {isLoading ? (
        <p>Ładowanie…</p>
      ) : items.length === 0 ? (
        <p className="text-muted-foreground">Nie masz jeszcze ogłoszeń.</p>
      ) : (
        <div className="space-y-3">
          {items.map((item) => (
            <Card key={item.id}>
              <CardContent className="p-4 space-y-2">
                <div className="flex justify-between gap-2">
                  <StatusBadge status={item.status as SubmissionStatus} />
                  <span className="text-xs text-muted-foreground">{item.category}</span>
                </div>
                <h3 className="font-bold">{item.title}</h3>
                <p className="text-sm text-muted-foreground line-clamp-2">{item.description}</p>
                {item.rejectionNote && (
                  <p className="text-xs text-destructive">{item.rejectionNote}</p>
                )}
              </CardContent>
            </Card>
          ))}
        </div>
      )}

      <Button variant="outline" asChild>
        <Link to="/ogloszenia">{pl.footer.classifiedsLinks[0].label}</Link>
      </Button>
    </div>
  );
}
