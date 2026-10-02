import { SubmissionForm } from "@/components/UserDashboard/SubmissionForm";
import pl from "@/i18n/pl";

export default function NewSubmissionPage() {
    return (
        <div className="max-w-5xl mx-auto space-y-8 animate-in fade-in zoom-in-95 duration-500">
            <div className="text-center md:text-left mb-8">
                <h1 className="text-4xl font-headline font-black mb-2">{pl.cms.reportNewEvent}</h1>
                <p className="text-muted-foreground text-lg">{pl.cms.reportNewEventLead}</p>
            </div>
            <SubmissionForm />
        </div>
    );
}
