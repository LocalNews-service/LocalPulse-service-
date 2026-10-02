import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import pl from "@/i18n/pl";

const CONSENT_KEY = "lp_cookie_consent";
const CMP_PUBLISHER_ID = import.meta.env.VITE_GOOGLE_CMP_PUBLISHER_ID?.trim();

declare global {
  interface Window {
    googlefc?: { callbackQueue?: Array<{ CONSENT_API_READY?: () => void }> };
    __tcfapi?: (
      command: string,
      version: number,
      callback: (tcData: unknown, success: boolean) => void
    ) => void;
  }
}

function loadGoogleCmp() {
  if (!CMP_PUBLISHER_ID || document.querySelector('script[data-google-cmp="1"]')) {
    return;
  }
  const script = document.createElement("script");
  script.async = true;
  script.src = `https://fundingchoicesmessages.google.com/i/pub-${CMP_PUBLISHER_ID}?ers=1`;
  script.dataset.googleCmp = "1";
  document.head.appendChild(script);
}

function openPrivacySettings() {
  if (typeof window.__tcfapi === "function") {
    window.__tcfapi("displayConsentUi", 2, () => {});
    return;
  }
  if (window.googlefc?.callbackQueue) {
    window.googlefc.callbackQueue.push({
      CONSENT_API_READY: () => {
        window.__tcfapi?.("displayConsentUi", 2, () => {});
      },
    });
  }
}

export default function CookieConsent() {
  const [visible, setVisible] = useState(false);

  useEffect(() => {
    loadGoogleCmp();
    const stored = localStorage.getItem(CONSENT_KEY);
    if (!stored) setVisible(true);
  }, []);

  const accept = () => {
    localStorage.setItem(CONSENT_KEY, "accepted");
    setVisible(false);
  };

  const manage = () => {
    openPrivacySettings();
  };

  if (!visible) {
    return (
      <button
        type="button"
        onClick={manage}
        className="fixed bottom-4 left-4 z-40 text-xs text-muted-foreground underline hover:text-foreground bg-card/90 backdrop-blur px-3 py-2 rounded-lg border shadow-sm"
        aria-label={pl.cookie.settingsLabel}
      >
        {pl.cookie.settingsShort}
      </button>
    );
  }

  return (
    <div
      role="dialog"
      aria-label={pl.cookie.bannerTitle}
      className="fixed bottom-0 inset-x-0 z-50 border-t border-primary/20 bg-card/95 backdrop-blur p-4 shadow-lg"
    >
      <div className="container max-w-4xl mx-auto flex flex-col sm:flex-row sm:items-center gap-4">
        <div className="flex-1 text-sm">
          <p className="font-semibold mb-1">{pl.cookie.bannerTitle}</p>
          <p className="text-muted-foreground leading-relaxed">{pl.cookie.bannerBody}</p>
          <p className="text-xs text-muted-foreground mt-2">{pl.cookie.tcfNotice}</p>
        </div>
        <div className="flex flex-wrap gap-2 shrink-0">
          <Button variant="outline" size="sm" onClick={manage}>
            {pl.cookie.manage}
          </Button>
          <Button size="sm" onClick={accept}>
            {pl.cookie.accept}
          </Button>
        </div>
      </div>
    </div>
  );
}
