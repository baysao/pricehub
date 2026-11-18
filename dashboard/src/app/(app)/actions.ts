"use server";

import { cookies } from "next/headers";
import { revalidatePath } from "next/cache";
import { LOCALE_COOKIE } from "@/i18n";

export async function setLocale(formData: FormData) {
  const next = formData.get("locale") === "en" ? "en" : "vi";
  (await cookies()).set(LOCALE_COOKIE, next, {
    path: "/",
    maxAge: 31_536_000,
    sameSite: "lax",
  });
  revalidatePath("/");
}
