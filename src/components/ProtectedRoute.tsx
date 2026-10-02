import { Navigate, useLocation } from "react-router-dom";
import { useAuth } from "@/contexts/AuthContext";
import { Loader2 } from "lucide-react";
import pl from "@/i18n/pl";
import { getLoginUrl } from "@/middleware/authRedirects";

interface Props {
  children: React.ReactNode;
  /** @deprecated użyj requireRole="editor" */
  requireAdmin?: boolean;
  requireRole?: "user" | "editor";
}

export default function ProtectedRoute({
  children,
  requireAdmin = false,
  requireRole,
}: Props) {
  const { isAuthenticated, isLoading, user, isEditor } = useAuth();
  const location = useLocation();

  const roleRequired = requireRole ?? (requireAdmin ? "editor" : undefined);

  if (isLoading) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-background">
        <div className="text-center space-y-3">
          <Loader2 className="h-8 w-8 animate-spin text-alert mx-auto" />
          <p className="text-sm text-muted-foreground">{pl.auth.checkingAuth}</p>
        </div>
      </div>
    );
  }

  if (!isAuthenticated || !user) {
    return (
      <Navigate
        to={getLoginUrl({
          mode: "login",
          redirect: location.pathname + location.search,
        })}
        replace
      />
    );
  }

  if (roleRequired === "editor" && !isEditor) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-background">
        <div className="text-center space-y-3 max-w-md">
          <h1 className="text-2xl font-black text-destructive">{pl.auth.accessDenied}</h1>
          <p className="text-muted-foreground">{pl.auth.accessDeniedDesc}</p>
          <a href="/" className="text-sm text-primary underline">
            {pl.auth.backToHome}
          </a>
        </div>
      </div>
    );
  }

  if (roleRequired === "user" && isEditor) {
    return <Navigate to="/editor" replace />;
  }

  return <>{children}</>;
}
