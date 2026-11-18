import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { getDictionary, getLocale } from "@/i18n";
import LoginForm from "./login-form";

const CORE_API_URL = process.env.CORE_API_URL ?? "http://127.0.0.1:8080";

export default async function LoginPage({
  searchParams,
}: {
  searchParams: Promise<{ consent?: string }>;
}) {
  const locale = await getLocale();
  const t = getDictionary(locale);
  const sp = await searchParams;

  const session = (await cookies()).get("ph_session")?.value;
  let consented = false;
  let loggedIn = false;

  if (session) {
    loggedIn = true;
    try {
      const res = await fetch(`${CORE_API_URL}/v1/me/consent`, {
        headers: { cookie: `ph_session=${session}` },
        cache: "no-store",
      });
      if (res.ok) {
        const body = (await res.json()) as { accepted?: boolean };
        consented = Boolean(body.accepted);
      }
    } catch {
      consented = false;
    }
    if (consented) {
      redirect("/");
    }
  }

  const showConsentStep = loggedIn && !consented;
  const consentFlag = sp.consent === "1";

  return (
    <LoginForm
      locale={locale}
      t={t}
      showConsentStep={showConsentStep || consentFlag}
    />
  );
}
