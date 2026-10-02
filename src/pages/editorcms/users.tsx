import { useQuery } from "@tanstack/react-query";
import { Card, CardContent } from "@/components/ui/card";
import { useAuth } from "@/contexts/AuthContext";
import { fetchEditorUsers } from "@/Api/service/editor.service";
import { StatusBadge } from "@/components/UserDashboard/StatusBadge";
import type { SubmissionStatus } from "@/lib/temporary-mock/mock";

export default function EditorUsersPage() {
  const { getToken } = useAuth();

  const { data: users = [], isLoading } = useQuery({
    queryKey: ["editor-users"],
    queryFn: async () => {
      const token = await getToken();
      if (!token) throw new Error("Brak tokenu");
      return fetchEditorUsers(token);
    },
  });

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-3xl font-black">Użytkownicy</h1>
        <p className="text-muted-foreground">
          Zarejestrowani użytkownicy i ich zgłoszenia.
        </p>
      </div>

      {isLoading ? (
        <p>Ładowanie…</p>
      ) : (
        <div className="space-y-4">
          {users.map((user) => (
            <Card key={user.id} className="border-none shadow-sm">
              <CardContent className="p-6 space-y-4">
                <div className="flex justify-between items-start gap-4">
                  <div>
                    <p className="font-bold text-lg">{user.name}</p>
                    <p className="text-sm text-muted-foreground">{user.email}</p>
                  </div>
                  <span className="text-sm font-semibold bg-slate-100 px-3 py-1 rounded-full">
                    {user.submissionsCount} zgłoszeń
                  </span>
                </div>

                {user.recentSubmissions.length > 0 ? (
                  <ul className="space-y-2 border-t pt-4">
                    {user.recentSubmissions.map((s) => (
                      <li
                        key={s.id}
                        className="text-sm flex flex-wrap items-center gap-2 justify-between"
                      >
                        <span className="line-clamp-1 flex-1">{s.locationName}</span>
                        <StatusBadge status={s.status as SubmissionStatus} />
                      </li>
                    ))}
                  </ul>
                ) : (
                  <p className="text-sm text-muted-foreground">Brak zgłoszeń.</p>
                )}
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
