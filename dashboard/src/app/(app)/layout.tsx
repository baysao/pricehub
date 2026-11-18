import { getDictionary, getLocale } from "@/i18n";
import { setLocale } from "./actions";
import NavLinks from "./nav-links";

// App shell per DESIGN.md: left sidebar on bg (wordmark + nav), top bar
// (workspace, locale toggle, avatar), content area. Phone layout is the base;
// the sidebar grid is a min-width layer with an explicit minmax(0,1fr) column (L-003).
export default async function AppLayout({
  children,
}: Readonly<{ children: React.ReactNode }>) {
  const locale = await getLocale();
  const t = getDictionary(locale);

  const navItems = (
    [
      ["/", "overview"],
      ["/feeds", "feeds"],
      ["/api-keys", "apiKeys"],
      ["/usage", "usage"],
      ["/billing", "billing"],
      ["/settings", "settings"],
    ] as const
  ).map(([href, key]) => ({ href, label: t.nav[key] }));

  const initials = t.topbar.workspaceSample
    .split(/\s+/)
    .slice(0, 2)
    .map((word) => word.charAt(0).toUpperCase())
    .join("");

  return (
    <div className="min-h-dvh flex flex-col lg:grid lg:grid-cols-[auto_minmax(0,1fr)]">
      <aside className="bg-bg border-b border-ink/20 lg:min-h-dvh lg:border-b-0 lg:border-r lg:border-ink/20">
        <div className="p-marginPage flex flex-col gap-gapSection">
          <p className="font-display font-display text-stepLead">{t.brand}</p>
          <NavLinks items={navItems} label={t.navLabel} />
        </div>
      </aside>
      <div className="flex flex-col min-w-0">
        <header className="flex items-center gap-gapFeatureBand border-b border-ink/20 p-marginPage">
          <p className="text-stepSmall">
            <span className="text-mutedLight">{t.topbar.workspaceLabel}</span>{" "}
            {t.topbar.workspaceSample}
          </p>
          <form action={setLocale} className="ml-auto">
            <input type="hidden" name="locale" value={locale === "vi" ? "en" : "vi"} />
            <button
              type="submit"
              className="rounded border border-ink px-gapSection text-stepSmall text-ink hover:bg-ink/10 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ink"
            >
              {t.localeToggle}
            </button>
          </form>
          <div
            aria-hidden="true"
            className="rounded-full bg-surface text-ink font-mono text-stepSmall flex items-center justify-center size-9 shrink-0"
          >
            {initials}
          </div>
        </header>
        <main className="grid grid-cols-[minmax(0,1fr)] p-marginPage flex-1">{children}</main>
      </div>
    </div>
  );
}
