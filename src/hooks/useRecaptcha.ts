import { useCallback, useEffect, useState } from "react";
import { isRecaptchaEnabled, RECAPTCHA_SITE_KEY } from "@/config/recaptcha";

declare global {
  interface Window {
    grecaptcha?: {
      ready: (cb: () => void) => void;
      execute: (siteKey: string, options: { action: string }) => Promise<string>;
    };
  }
}

let scriptLoading: Promise<void> | null = null;

function loadRecaptchaScript(): Promise<void> {
  if (!isRecaptchaEnabled) return Promise.resolve();
  if (window.grecaptcha) return Promise.resolve();
  if (scriptLoading) return scriptLoading;

  scriptLoading = new Promise((resolve, reject) => {
    const existing = document.querySelector('script[data-recaptcha="v3"]');
    if (existing) {
      existing.addEventListener("load", () => resolve());
      return;
    }

    const script = document.createElement("script");
    script.src = `https://www.google.com/recaptcha/api.js?render=${RECAPTCHA_SITE_KEY}`;
    script.async = true;
    script.defer = true;
    script.dataset.recaptcha = "v3";
    script.onload = () => resolve();
    script.onerror = () => reject(new Error("Nie udało się załadować reCAPTCHA"));
    document.head.appendChild(script);
  });

  return scriptLoading;
}

export function useRecaptcha() {
  const [ready, setReady] = useState(!isRecaptchaEnabled);

  useEffect(() => {
    if (!isRecaptchaEnabled) return;
    loadRecaptchaScript()
      .then(() => setReady(true))
      .catch(() => setReady(false));
  }, []);

  const getToken = useCallback(
    async (action: string) => {
      if (!isRecaptchaEnabled) return "";
      await loadRecaptchaScript();
      if (!window.grecaptcha) return "";
      return new Promise<string>((resolve) => {
        window.grecaptcha?.ready(() => {
          window.grecaptcha
            ?.execute(RECAPTCHA_SITE_KEY, { action })
            .then(resolve)
            .catch(() => resolve(""));
        });
      });
    },
    []
  );

  return { ready, getToken, enabled: isRecaptchaEnabled };
}
