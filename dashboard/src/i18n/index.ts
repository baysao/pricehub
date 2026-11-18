import { cookies } from "next/headers";
import vi from "./vi.json";
import en from "./en.json";

export type Locale = "vi" | "en";
export type Dictionary = typeof vi;

// Default locale is vi (OQ11); en is kept per plan 05-01.
const DEFAULT_LOCALE: Locale = "vi";
export const LOCALE_COOKIE = "ph_locale";

const dictionaries: Record<Locale, Dictionary> = { vi, en };

export function getDictionary(locale: Locale): Dictionary {
  return dictionaries[locale] ?? dictionaries[DEFAULT_LOCALE];
}

export async function getLocale(): Promise<Locale> {
  const value = (await cookies()).get(LOCALE_COOKIE)?.value;
  return value === "en" ? "en" : DEFAULT_LOCALE;
}
