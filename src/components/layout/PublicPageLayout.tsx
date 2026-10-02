import { Link } from "react-router-dom";
import { ArrowLeft } from "lucide-react";
import Header from "@/components/Header";
import Footer from "@/components/footer";
import SEOHead from "@/components/SEOHead";
import pl from "@/i18n/pl";

interface PublicPageLayoutProps {
  title: string;
  description: string;
  backTo?: { href: string; label: string };
  children: React.ReactNode;
}

export default function PublicPageLayout({
  title,
  description,
  backTo = { href: "/", label: pl.nav.home },
  children,
}: PublicPageLayoutProps) {
  return (
    <div className="min-h-screen bg-background flex flex-col">
      <SEOHead title={`${title} — ${pl.appName}`} description={description} type="website" />
      <Header />

      <main className="container flex-1 py-8 md:py-12">
        <Link
          to={backTo.href}
          className="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-primary mb-6 transition-colors"
        >
          <ArrowLeft className="h-4 w-4" />
          {backTo.label}
        </Link>

        <header className="max-w-3xl mb-10">
          <h1 className="text-3xl md:text-4xl font-black text-foreground tracking-tight">
            {title}
          </h1>
          <p className="mt-3 text-muted-foreground leading-relaxed">{description}</p>
        </header>

        <div className="max-w-3xl">{children}</div>
      </main>

      <Footer />
    </div>
  );
}
