import type { Metadata } from "next";
import { Hanken_Grotesk, JetBrains_Mono } from "next/font/google";
import { getDictionary, getLocale } from "@/i18n";
import "./globals.css";

// Loaded faces bind to the var() prefixes the token generator prepends in
// tailwind.config.ts (fontFamily.display/body/mono).
const hanken = Hanken_Grotesk({
  subsets: ["vietnamese", "latin", "latin-ext"],
  variable: "--font-hanken",
});
const jetbrains = JetBrains_Mono({
  subsets: ["vietnamese", "latin", "latin-ext"],
  variable: "--font-jetbrains",
});

export async function generateMetadata(): Promise<Metadata> {
  const t = getDictionary(await getLocale());
  return { title: t.metadataTitle, description: t.metadataDescription };
}

export default async function RootLayout({
  children,
}: Readonly<{ children: React.ReactNode }>) {
  const locale = await getLocale();
  return (
    <html lang={locale}>
      <body
        className={`${hanken.variable} ${jetbrains.variable} font-body bg-bg text-ink`}
      >
        {children}
      </body>
    </html>
  );
}
