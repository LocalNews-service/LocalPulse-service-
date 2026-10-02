import { Link } from "react-router-dom";
import { Card, CardContent } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { StatusBadge } from "@/components/UserDashboard/StatusBadge";
import type { SubmissionStatus } from "@/lib/temporary-mock/mock";

interface ModerationItem {
  id: string;
  status: string;
  statusCode?: string;
  title?: string;
  name?: string;
  location?: string;
  locationName?: string;
  description: string;
  user?: { name?: string; email?: string };
}

interface ModerationQueueProps {
  items: ModerationItem[];
  isLoading: boolean;
  emptyLabel: string;
  onReview: (id: string, action: "approve" | "reject") => void;
  isPending: boolean;
  composeHref?: (id: string) => string;
}

export function ModerationQueue({
  items,
  isLoading,
  emptyLabel,
  onReview,
  isPending,
  composeHref,
}: ModerationQueueProps) {
  if (isLoading) return <p>Ładowanie…</p>;
  if (items.length === 0) return <p className="text-muted-foreground">{emptyLabel}</p>;

  return (
    <div className="space-y-3">
      {items.map((item) => (
        <Card key={item.id} className="border shadow-sm">
          <CardContent className="p-4 space-y-3">
            <div className="flex flex-wrap justify-between gap-2">
              <StatusBadge status={item.status as SubmissionStatus} />
              {item.user && (
                <span className="text-xs text-muted-foreground">
                  {item.user.name ?? item.user.email}
                </span>
              )}
            </div>
            <h3 className="font-bold">
              {item.title ?? item.name ?? item.locationName ?? item.location}
            </h3>
            <p className="text-sm text-muted-foreground line-clamp-3">{item.description}</p>
            {(item.location || item.locationName) && (
              <p className="text-xs text-muted-foreground">{item.location ?? item.locationName}</p>
            )}
            <div className="flex flex-wrap gap-2">
              {item.statusCode === "PENDING" && (
                <>
                  <Button
                    size="sm"
                    disabled={isPending}
                    onClick={() => onReview(item.id, "approve")}
                  >
                    Zatwierdź
                  </Button>
                  <Button
                    size="sm"
                    variant="outline"
                    disabled={isPending}
                    onClick={() => onReview(item.id, "reject")}
                  >
                    Odrzuć
                  </Button>
                </>
              )}
              {composeHref && item.statusCode === "APPROVED" && (
                <Button size="sm" variant="secondary" asChild>
                  <Link to={composeHref(item.id)}>Napisz post</Link>
                </Button>
              )}
            </div>
          </CardContent>
        </Card>
      ))}
    </div>
  );
}
