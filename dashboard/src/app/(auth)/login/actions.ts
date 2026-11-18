"use server";

import { cookies } from "next/headers";
import { redirect } from "next/navigation";

const CORE_API_URL = process.env.CORE_API_URL ?? "http://127.0.0.1:8080";

export async function submitConsent() {
  const session = (await cookies()).get("ph_session")?.value;
  if (!session) {
    redirect("/login");
  }
  try {
    await fetch(`${CORE_API_URL}/v1/me/consent`, {
      method: "POST",
      headers: {
        cookie: `ph_session=${session}`,
        "x-csrf-token": (await cookies()).get("ph_csrf")?.value ?? "",
      },
    });
  } catch {
    // fail closed: stay on login
  }
  redirect("/");
}
