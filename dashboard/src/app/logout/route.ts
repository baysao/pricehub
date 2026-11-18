import { cookies } from "next/headers";
import { NextResponse } from "next/server";
import type { NextRequest } from "next/server";

const CORE_API_URL = process.env.CORE_API_URL ?? "http://127.0.0.1:8080";

export async function POST(request: NextRequest) {
  const jar = await cookies();
  const session = jar.get("ph_session")?.value;
  const csrf = jar.get("ph_csrf")?.value;

  if (session) {
    try {
      await fetch(`${CORE_API_URL}/v1/auth/logout`, {
        method: "POST",
        headers: {
          cookie: `ph_session=${session}`,
          "x-csrf-token": csrf ?? "",
        },
      });
    } catch {
      // best effort; still clear cookies
    }
  }

  jar.delete("ph_session");
  jar.delete("ph_csrf");

  return NextResponse.redirect(new URL("/login", request.url), 303);
}
