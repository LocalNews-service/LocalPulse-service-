import { computed, ref } from "vue";
import { defineStore } from "pinia";
import {
  currentUser,
  fetchSession,
  login as loginRequest,
  logout as logoutRequest,
  register as registerRequest,
} from "@/api/auth.api";
import type { RegisterPayload, SessionInfo } from "@/api/auth.api";
import { AUTH_STORAGE_KEYS, isApiSessionToken } from "@/lib/auth-redirects";
import type { AuthSession, AuthUser } from "@/types";

interface StoredSession {
  user: AuthUser | null;
  token: string | null;
}

function readStoredSession(): StoredSession {
  try {
    const token = localStorage.getItem(AUTH_STORAGE_KEYS.token);
    const rawUser =
      localStorage.getItem(AUTH_STORAGE_KEYS.user) ??
      localStorage.getItem(AUTH_STORAGE_KEYS.legacyUser);

    if (!rawUser || !token || !isApiSessionToken(token)) {
      return { user: null, token: null };
    }

    return { user: JSON.parse(rawUser) as AuthUser, token };
  } catch {
    return { user: null, token: null };
  }
}

function persistSession(session: AuthSession | null): void {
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

export const useAuthStore = defineStore("auth", () => {
  const user = ref<AuthUser | null>(null);
  const token = ref<string | null>(null);
  const isLoading = ref(true);
  const initialized = ref(false);

  const isAuthenticated = computed(() => Boolean(user.value));
  const isEditor = computed(() => user.value?.role === "editor");
  const isAdmin = computed(() => user.value?.role === "editor");

  function setSession(session: AuthSession): void {
    if (!isApiSessionToken(session.token)) return;
    user.value = session.user;
    token.value = session.token;
    persistSession(session);
  }

  function clearSession(): void {
    user.value = null;
    token.value = null;
    persistSession(null);
  }

  function sessionUser(info: SessionInfo): AuthUser {
    return {
      id: info.userId,
      email: info.email,
      name: info.name,
      role: info.role === "editor" ? "editor" : "user",
    };
  }

  async function restoreFromCookie(): Promise<boolean> {
    try {
      const info = await fetchSession();
      user.value = sessionUser(info);
      token.value = token.value ?? "";
      return true;
    } catch {
      return false;
    }
  }

  async function restore(): Promise<void> {
    if (initialized.value) return;
    initialized.value = true;

    const stored = readStoredSession();
    if (!stored.token || !stored.user) {
      persistSession(null);
      await restoreFromCookie();
      isLoading.value = false;
      return;
    }

    try {
      const verified = await currentUser(stored.token);
      user.value = verified;
      token.value = stored.token;
      persistSession({ token: stored.token, user: verified });
    } catch {
      clearSession();
      await restoreFromCookie();
    } finally {
      isLoading.value = false;
    }
  }

  async function login(email: string, password: string, role?: "user" | "editor", recaptchaToken?: string) {
    const session = await loginRequest({ email, password, role, recaptchaToken });
    setSession(session);
    return session;
  }

  async function register(payload: RegisterPayload) {
    const response = await registerRequest(payload);
    if (response.token && response.user) {
      setSession({ token: response.token, user: response.user });
    }
    return response;
  }

  async function logout(): Promise<void> {
    const activeToken = token.value;
    clearSession();
    if (activeToken) {
      await logoutRequest(activeToken).catch(() => undefined);
    }
  }

  async function getToken(): Promise<string | null> {
    if (!initialized.value) {
      await restore();
    }
    return token.value;
  }

  return {
    user,
    token,
    isLoading,
    isAuthenticated,
    isEditor,
    isAdmin,
    setSession,
    clearSession,
    restore,
    login,
    register,
    logout,
    getToken,
  };
});
