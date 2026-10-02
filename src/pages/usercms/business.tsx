import { Link } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { Card, CardContent } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { StatusBadge } from "@/components/UserDashboard/StatusBadge";
import { useAuth } from "@/contexts/AuthContext";
import { fetchMyBusinesses } from "@/Api/service/business.service";
import type { SubmissionStatus } from "@/lib/temporary-mock/mock";

export default function UserBusinessPage() {
  const { getToken } = useAuth();

  const { data: items = [], isLoading } = useQuery({
    queryKey: ["my-business"],
    queryFn: async () => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return fetchMyBusinesses(token);
    },
  });

  return (
    <div className="space-y-8">
      <div className="flex flex-wrap justify-between gap-4">
        <div>
          <h1 className="text-3xl md:text-5xl font-black tracking-tight">Moje firmy</h1>
          <p className="text-muted-foreground text-lg mt-2">
            Zgłoszenia do katalogu firm — widoczne po akceptacji redakcji.
          </p>
        </div>
        <Button asChild>
          <Link to="/user/business/new">Dodaj firmę</Link>
        </Button>
      </div>

      {isLoading ? (
        <p>Ładowanie…</p>
      ) : items.length === 0 ? (
        <p className="text-muted-foreground">Brak wpisów w katalogu.</p>
      ) : (
        <div className="space-y-3">
          {items.map((item) => (
            <Card key={item.id}>
              <CardContent className="p-4 space-y-2">
                <StatusBadge status={item.status as SubmissionStatus} />
                <h3 className="font-bold">{item.name}</h3>
                <p className="text-sm text-muted-foreground">{item.address}</p>
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
