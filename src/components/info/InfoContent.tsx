import type { FooterPageContent } from "@/content/footerPages";
import { Button } from "@/components/ui/button";
import { Link } from "react-router-dom";

interface InfoContentProps {
  content: FooterPageContent;
  cta?: { label: string; href: string };
}

export function InfoContent({ content, cta }: InfoContentProps) {
  return (
    <article className="space-y-8">
      {content.sections.map((section, i) => (
        <section
          key={i}
          className="rounded-xl border border-primary/10 bg-card p-6 shadow-sm"
        >
          {section.heading && (
            <h2 className="text-lg font-bold text-primary mb-3">{section.heading}</h2>
          )}
          {section.paragraphs.map((p, j) => (
            <p key={j} className="text-sm text-foreground/90 leading-relaxed mb-3 last:mb-0">
              {p}
            </p>
          ))}
          {section.list && section.list.length > 0 && (
            <ul className="mt-2 space-y-2 text-sm text-foreground/90 list-disc list-inside">
              {section.list.map((item, k) => (
                <li key={k}>{item}</li>
              ))}
            </ul>
          )}
        </section>
      ))}

      {cta && (
        <Button asChild className="mt-4">
          <Link to={cta.href}>{cta.label}</Link>
        </Button>
      )}
    </article>
  );
}
