import { NextResponse } from "next/server";
import type { NextRequest } from "next/server";

const PUBLIC_PATHS = ["/login", "/terms", "/privacy", "/logout"];

const CORE_API_URL = process.env.CORE_API_URL ?? "http://127.0.0.1:8080";

export async function middleware(request: NextRequest) {
  const { pathname } = request.nextUrl;

  // Dev-only bypass so views can be smoke-tested without a live core-api.
  // Production leaves DASHBOARD_DEV_NO_AUTH unset, so auth stays enforced.
  if (process.env.DASHBOARD_DEV_NO_AUTH === "1") {
    return NextResponse.next();
  }

  // Public surfaces: always pass.
  if (PUBLIC_PATHS.some((p) => pathname === p || pathname.startsWith(p + "/"))) {
    return NextResponse.next();
  }

  const session = request.cookies.get("ph_session")?.value;
  if (!session) {
    const url = request.nextUrl.clone();
    url.pathname = "/login";
    url.search = "";
    return NextResponse.redirect(url);
  }

  // Consent enforcement: fail closed on any API error.
  try {
    const res = await fetch(`${CORE_API_URL}/v1/me/consent`, {
      headers: { cookie: request.headers.get("cookie") ?? "" },
      cache: "no-store",
      signal: AbortSignal.timeout(5000),
    });
    if (!res.ok) {
      throw new Error(`consent status ${res.status}`);
    }
    const body = (await res.json()) as { accepted?: boolean };
    if (!body.accepted) {
      const url = request.nextUrl.clone();
      url.pathname = "/login";
      url.search = "?consent=1";
      return NextResponse.redirect(url);
    }
  } catch {
    const url = request.nextUrl.clone();
    url.pathname = "/login";
    url.search = "";
    return NextResponse.redirect(url);
  }

  return NextResponse.next();
}

export const config = {
  matcher: ["/((?!_next/static|_next/image|favicon.ico|.*\\..*).*)"],
};
