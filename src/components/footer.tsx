import { Link } from "react-router-dom";
import {
  Phone,
  Mail,
  Megaphone,
  Building2,
  Sparkles,
  MapPin,
  FileText,
  Github,
} from "lucide-react";
import pl from "@/i18n/pl";

const legalLinks = [
  { to: "/o-nas", label: pl.footer.about },
  { to: "/redakcja", label: pl.footer.editorial },
  { to: "/reklama", label: pl.footer.advertising },
  { to: "/kontakt", label: pl.footer.contact },
  { to: "/polityka-prywatnosci", label: pl.footer.privacy },
  { to: "/regulamin", label: pl.footer.terms },
];

export default function Footer() {
  return (
    <footer className="mt-auto border-t border-primary/20 bg-primary text-primary-foreground">
      <div className="container py-10 md:py-14">
        <div className="grid grid-cols-1 gap-10 sm:grid-cols-2 lg:grid-cols-12 lg:gap-8">
          {/* Brand */}
          <div className="lg:col-span-4">
            <Link to="/" className="inline-flex items-center gap-2 mb-4">
              <div className="h-9 w-9 rounded-full bg-white/15 ring-1 ring-white/25" />
              <span className="text-xl font-black tracking-tight">
                {pl.branding.logoPrefix}
                <span className="text-white/90">{pl.branding.logoSuffix}</span>
              </span>
            </Link>
            <p className="text-sm text-primary-foreground/75 leading-relaxed max-w-sm">
              {pl.footer.tagline}
            </p>
            <div className="mt-4 flex flex-wrap gap-3">
              <Link
                to="/mapa"
                className="inline-flex items-center gap-1.5 text-sm font-medium text-white/90 hover:text-white transition-colors"
              >
                <MapPin className="h-4 w-4" />
                {pl.nav.map}
              </Link>
              <a
                href="https://github.com/Xmausix/Bi-gorajskie-og-oszenia"
                target="_blank"
                rel="noreferrer"
                className="inline-flex items-center gap-1.5 text-sm font-medium text-white/90 hover:text-white transition-colors"
              >
                <Github className="h-4 w-4" />
                Repo ogłoszeń
              </a>
            </div>
          </div>

          {/* Kontakt */}
          <div className="lg:col-span-2">
            <h3 className="flex items-center gap-2 font-bold text-sm uppercase tracking-wide mb-4 text-white/90">
              <Phone className="h-4 w-4" />
              {pl.footer.callUs}
            </h3>
            <p className="text-xs text-primary-foreground/70 mb-1">
              {pl.footer.emergencyPhone}
            </p>
            <a
              href="tel:533188100"
              className="text-xl font-black hover:text-white transition-colors"
            >
              533 188 100
            </a>
            <h3 className="flex items-center gap-2 font-bold text-sm uppercase tracking-wide mt-6 mb-3 text-white/90">
              <Mail className="h-4 w-4" />
              {pl.footer.writeUs}
            </h3>
            <a
              href="mailto:redakcja@112bilgoraj.pl"
              className="text-sm font-semibold break-all hover:underline"
            >
              redakcja@112bilgoraj.pl
            </a>
          </div>

          {/* Ogłoszenia */}
          <div className="lg:col-span-2">
            <h3 className="flex items-center gap-2 font-bold text-sm uppercase tracking-wide mb-4 text-white/90">
              <Megaphone className="h-4 w-4" />
              {pl.footer.classifieds}
            </h3>
            <ul className="space-y-2.5 text-sm">
              {pl.footer.classifiedsLinks.map((item) => (
                <li key={item.to}>
                  <Link
                    to={item.to}
                    className="text-primary-foreground/85 hover:text-white hover:underline transition-colors"
                  >
                    {item.label}
                  </Link>
                </li>
              ))}
            </ul>
          </div>

          {/* Katalog firm */}
          <div className="lg:col-span-2">
            <h3 className="flex items-center gap-2 font-bold text-sm uppercase tracking-wide mb-4 text-white/90">
              <Building2 className="h-4 w-4" />
              {pl.footer.business}
            </h3>
            <ul className="space-y-2.5 text-sm">
              {pl.footer.businessLinks.map((item) => (
                <li key={item.to}>
                  <Link
                    to={item.to}
                    className="text-primary-foreground/85 hover:text-white hover:underline transition-colors"
                  >
                    {item.label}
                  </Link>
                </li>
              ))}
            </ul>
          </div>

          {/* Nie przegap */}
          <div className="lg:col-span-2">
            <h3 className="flex items-center gap-2 font-bold text-sm uppercase tracking-wide mb-4 text-white/90">
              <Sparkles className="h-4 w-4" />
              {pl.footer.highlights}
            </h3>
            <p className="text-xs text-primary-foreground/70 mb-3">
              {pl.footer.highlightsDesc}
            </p>
            <Link
              to="/wydarzenia"
              className="block rounded-lg bg-white/10 hover:bg-white/20 transition p-4 text-sm font-semibold"
            >
              {pl.footer.seeEvents}
            </Link>
          </div>
        </div>

        {/* Legal bar */}
        <div className="mt-10 pt-6 border-t border-white/15">
          <div className="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
            <nav className="flex flex-wrap gap-x-5 gap-y-2 text-xs">
              {legalLinks.map((item) => (
                <Link
                  key={item.to}
                  to={item.to}
                  className="text-primary-foreground/75 hover:text-white transition-colors"
                >
                  {item.label}
                </Link>
              ))}
            </nav>
            <p className="text-xs text-primary-foreground/60 flex items-center gap-1.5">
              <FileText className="h-3.5 w-3.5 shrink-0" />
              © {new Date().getFullYear()} {pl.footer.copyright}
            </p>
          </div>
        </div>
      </div>
    </footer>
  );
}
