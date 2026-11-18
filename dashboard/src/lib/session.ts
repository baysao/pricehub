// Session helpers for the pricehub dashboard identity plane (plan 05-01 task 3).
// The session cookie (ph_session) is HttpOnly on the core origin, so the browser
// cannot read it; server components probe /v1/me with the cookie forwarded, and
// middleware gates on cookie presence only.

export const SESSION_COOKIE = "ph_session";
export const CSRF_COOKIE = "ph_csrf";

export type SessionCookieOptions = {
  httpOnly?: boolean;
  secure?: boolean;
  sameSite?: "lax" | "strict" | "none";
  path?: string;
  maxAge?: number;
};

export const sessionCookieDefaults: SessionCookieOptions = {
  httpOnly: true,
  secure: process.env.NODE_ENV === "production",
  sameSite: "lax",
  path: "/",
  maxAge: 60 * 60 * 8, // 8h, matches core-api session TTL
};

export interface SessionUser {
  user_id: string;
  email: string;
  csrf_token: string;
  expires_at: string;
}

export function apiBase(): string {
  if (typeof window !== "undefined") {
    return process.env.NEXT_PUBLIC_API_BASE_URL ?? "";
  }
  return process.env.API_BASE_URL ?? process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://127.0.0.1:8080";
}

export async function getSession(cookieHeader: string): Promise<SessionUser | null> {
  if (!cookieHeader.includes(`${SESSION_COOKIE}=`)) return null;
  try {
    const res = await fetch(`${apiBase()}/v1/me`, {
      headers: { cookie: cookieHeader },
      cache: "no-store",
    });
    if (!res.ok) return null;
    return (await res.json()) as SessionUser;
  } catch {
    return null;
  }
}

export async function getConsent(cookieHeader: string): Promise<{ accepted: boolean; tos_version: string } | null> {
  try {
    const res = await fetch(`${apiBase()}/v1/me/consent`, {
      headers: { cookie: cookieHeader },
      cache: "no-store",
    });
    if (!res.ok) return null;
    return (await res.json()) as { accepted: boolean; tos_version: string };
  } catch {
    return null;
  }
}
