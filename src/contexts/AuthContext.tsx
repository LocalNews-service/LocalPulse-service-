import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
} from "react";
import { fetchCurrentUser } from "@/Api/service/auth.service";
import { AUTH_STORAGE_KEYS, isApiSessionToken } from "@/middleware/authRedirects";

export interface User {
  id: string;
  email: string;
  name?: string;
  role: "user" | "editor";
}

export interface AuthSession {
  token: string;
  user: User;
}

interface AuthContextType {
  user: User | null;
  token: string | null;
  isAuthenticated: boolean;
  isLoading: boolean;
  isEditor: boolean;
  isAdmin: boolean;
  setSession: (session: AuthSession) => void;
  logout: () => void;
  getToken: () => Promise<string | null>;
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

function readStoredSession(): { user: User | null; token: string | null } {
  try {
    const token = localStorage.getItem(AUTH_STORAGE_KEYS.token);
    const rawUser =
      localStorage.getItem(AUTH_STORAGE_KEYS.user) ??
      localStorage.getItem(AUTH_STORAGE_KEYS.legacyUser);

    if (!rawUser || !token || !isApiSessionToken(token)) {
      return { user: null, token: null };
    }

    return { user: JSON.parse(rawUser) as User, token };
  } catch {
    return { user: null, token: null };
  }
}

function persistSession(session: AuthSession | null) {
  if (!session) {
    localStorage.removeItem(AUTH_STORAGE_KEYS.user);
    localStorage.removeItem(AUTH_STORAGE_KEYS.token);
    localStorage.removeItem(AUTH_STORAGE_KEYS.legacyUser);
    localStorage.removeItem("user");
    return;
  }

  localStorage.setItem(AUTH_STORAGE_KEYS.user, JSON.stringify(session.user));
  localStorage.setItem(AUTH_STORAGE_KEYS.token, session.token);
  localStorage.removeItem(AUTH_STORAGE_KEYS.legacyUser);
  localStorage.removeItem("user");
}

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [user, setUser] = useState<User | null>(null);
  const [token, setToken] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    let cancelled = false;

    async function restoreSession() {
      const stored = readStoredSession();
      if (!stored.token || !stored.user) {
        persistSession(null);
        if (!cancelled) {
          setUser(null);
          setToken(null);
          setIsLoading(false);
        }
        return;
      }

      try {
        const verifiedUser = await fetchCurrentUser(stored.token);
        const session: AuthSession = { token: stored.token, user: verifiedUser };
        persistSession(session);
        if (!cancelled) {
          setUser(verifiedUser);
          setToken(stored.token);
        }
      } catch {
        persistSession(null);
        if (!cancelled) {
          setUser(null);
          setToken(null);
        }
      } finally {
        if (!cancelled) setIsLoading(false);
      }
    }

    restoreSession();
    return () => {
      cancelled = true;
    };
  }, []);

  const setSession = useCallback((session: AuthSession) => {
    if (!isApiSessionToken(session.token)) return;
    setUser(session.user);
    setToken(session.token);
    persistSession(session);
  }, []);

  const logout = useCallback(() => {
    const currentToken = token;
    setUser(null);
    setToken(null);
    persistSession(null);
    if (currentToken) {
      fetch("/api/auth/logout", {
        method: "POST",
        headers: { Authorization: `Bearer ${currentToken}` },
      }).catch(() => {});
    }
  }, [token]);

  const getToken = useCallback(async () => token, [token]);

  const value = useMemo(
    () => ({
      user,
      token,
      isAuthenticated: Boolean(user && token && isApiSessionToken(token)),
      isLoading,
      isEditor: user?.role === "editor",
      isAdmin: user?.role === "editor",
      setSession,
      logout,
      getToken,
    }),
    [user, token, isLoading, setSession, logout, getToken]
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error("useAuth must be used within AuthProvider");
  }
  return context;
}
