import { locales, pageURL, preferredLocale, rememberLocale, type Locale } from "../routes";
import { useHydrated } from "../Example";
import { copy } from "./index";

export const names = {
  ru: "Русский",
  en: "English",
  es: "Español",
  "pt-BR": "Português (Brasil)",
  de: "Deutsch",
  fr: "Français",
  "zh-CN": "简体中文",
};

export function LanguagePicker({ locale, lesson }: { locale: Locale; lesson: boolean }) {
  const ready = useHydrated();
  const saved = ready ? preferredLocale() : "ru";
  return (
    <span className="public-language">
      {locale === "ru" && saved !== "ru" && (
        <a
          lang={saved}
          href={pageURL(saved, lesson)}
          title={names[saved]}
          aria-label={names[saved]}
        >
          {saved.toUpperCase()}
        </a>
      )}
      <select
        aria-label={copy(locale).language}
        value={locale}
        disabled={!ready}
        onChange={(event) => {
          const next = locales.find((value) => value === event.target.value);
          if (next) {
            rememberLocale(next);
            window.location.assign(pageURL(next, lesson));
          }
        }}
      >
        {locales.map((value) => (
          <option lang={value} key={value} value={value}>
            {names[value]}
          </option>
        ))}
      </select>
    </span>
  );
}
