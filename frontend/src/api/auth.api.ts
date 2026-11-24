import { request } from "./client";
import type { AuthSession, AuthUser } from "@/types";

export interface LoginPayload {
  email: string;
  password: string;
  role?: "user" | "editor";
  recaptchaToken?: string;
}

export interface RegisterPayload {
  name: string;
  email: string;
  password: string;
  confirmPassword: string;
  acceptTerms: boolean;
  role?: "user" | "editor";
  recaptchaToken?: string;
}

export interface RegisterResponse {
  message?: string;
  userId?: string;
  token?: string;
  user?: AuthUser;
}

export function login(payload: LoginPayload): Promise<AuthSession> {
  return request<AuthSession>("/auth/login", { method: "POST", body: payload });
}

export function register(payload: RegisterPayload): Promise<RegisterResponse> {
  return request<RegisterResponse>("/auth/register", { method: "POST", body: payload });
}

export function currentUser(token: string): Promise<AuthUser> {
  return request<{ user: AuthUser }>("/auth/me", { token }).then((response) => response.user);
}

export interface SessionInfo {
  userId: string;
  role: string;
  email: string;
  name?: string;
}

export function fetchSession(): Promise<SessionInfo> {
  return request<SessionInfo>("/auth/session");
}

export function logout(token: string): Promise<{ ok: boolean }> {
  return request<{ ok: boolean }>("/auth/logout", { method: "POST", token });
}
