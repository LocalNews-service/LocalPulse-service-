import type { SubmissionStatus } from "@/lib/temporary-mock/mock";
import { Badge } from "@/components/ui/badge";

const labels: Record<SubmissionStatus, string> = {
  "czeka na realizację": "Oczekuje",
  zatwierdzone: "Zatwierdzone",
  "wrzucone na serwis": "Opublikowane",
  odrzucone: "Odrzucone",
};

const variants: Record<SubmissionStatus, string> = {
  "czeka na realizację": "bg-amber-100 text-amber-800",
  zatwierdzone: "bg-blue-100 text-blue-800",
  "wrzucone na serwis": "bg-emerald-100 text-emerald-800",
  odrzucone: "bg-rose-100 text-rose-800",
};

export function StatusBadge({ status }: { status: SubmissionStatus }) {
  return (
    <Badge className={variants[status]} variant="secondary">
      {labels[status]}
    </Badge>
  );
}
