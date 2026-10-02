import { Navigate, useSearchParams } from "react-router-dom";
import { useAuth } from "@/contexts/AuthContext";
import { getPostLoginPath } from "@/middleware/authRedirects";
import { Loader2 } from "lucide-react";

interface Props {
  children: React.ReactNode;
}

export default function GuestOnlyRoute({ children }: Props) {
  const { isAuthenticated, isLoading, user } = useAuth();
  const [searchParams] = useSearchParams();

  if (isLoading) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
      </div>
    );
  }

  if (isAuthenticated && user) {
    const redirect = searchParams.get("redirect");
    const role = user.role === "editor" ? "editor" : "user";
    return <Navigate to={getPostLoginPath(role, redirect)} replace />;
  }

  return <>{children}</>;
}
