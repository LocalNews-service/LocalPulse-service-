import { type ReactNode, useEffect } from "react";
import { useLocation, useNavigate } from "react-router-dom";
import { toast } from "sonner";
import { useApiAuth } from "@/hooks/useApi";
import pl from "@/i18n/pl";
import { getLoginUrl } from "@/middleware/authRedirects";
import CookieConsent from "@/components/CookieConsent";
import NotificationPrompt from "@/components/NotificationPrompt";
import { isCmsRoute } from "@/lib/isCmsRoute";

/**
 * AppShell — globalne efekty uboczne (API auth, monity logowania).
 */
export default function AppShell({ children }: { children: ReactNode }) {
  useApiAuth();
  const location = useLocation();
  const navigate = useNavigate();

  useEffect(() => {
    const params = new URLSearchParams(location.search);
    if (params.get("login") !== "required") return;

    toast.info(pl.auth.loginRequired);
    navigate(
      getLoginUrl({
        mode: "login",
        redirect: location.pathname === "/" ? undefined : location.pathname,
      }),
      { replace: true }
    );
  }, [location.search, location.pathname, navigate]);

  const cms = isCmsRoute(location.pathname);

  return (
    <div className={cms ? undefined : "public-site min-h-screen"}>
      {children}
      {!cms && <CookieConsent />}
      {!cms && <NotificationPrompt />}
    </div>
  );
}
