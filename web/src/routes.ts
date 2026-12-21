export const pages = ["/", "/lesson/", "/login/"] as const;
export type Page = (typeof pages)[number];

export const locales = ["ru", "en", "es", "pt-BR", "de", "fr", "zh-CN"] as const;
export type Locale = (typeof locales)[number];

export function pageURL(locale: Locale, lesson: boolean) {
  return (locale === "ru" ? "" : "/" + locale) + (lesson ? "/lesson/" : "/");
}

export function localeOf(path: string): Locale {
  return (
    locales.find(
      (locale) =>
        locale !== "ru" && (path === pageURL(locale, false) || path === pageURL(locale, true)),
    ) ?? "ru"
  );
}

export function pagePath(path: string) {
  if (localeOf(path) !== "ru") return path.endsWith("/lesson/") ? "/lesson/" : "/";
  return pages.find((page) => path === page || path === page + "index.html");
}

export function legacyPath(hash: string) {
  if (hash === "#login") return "/login/";
  if (hash === "#lesson") return "/lesson/";
}

const storageKey = "study:public-language";
export function preferredLocale(): Locale {
  try {
    const saved = localStorage.getItem(storageKey);
    return locales.find((locale) => locale === saved) ?? "ru";
  } catch {
    return "ru";
  }
}
export function rememberLocale(locale: Locale) {
  try {
    localStorage.setItem(storageKey, locale);
  } catch {
    // When storage is blocked, the URL still carries the selected language.
  }
}
