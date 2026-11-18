import { getDictionary, getLocale } from "@/i18n";

export default async function AuthLayout({
  children,
}: Readonly<{ children: React.ReactNode }>) {
  const locale = await getLocale();
  const t = getDictionary(locale);

  return (
    <div className="min-h-dvh flex items-center justify-center bg-bg text-ink p-marginPage">
      <div className="w-full max-w-md">
        <p className="font-display text-stepLead text-ink mb-gapSection">{t.brand}</p>
        {children}
      </div>
    </div>
  );
}
