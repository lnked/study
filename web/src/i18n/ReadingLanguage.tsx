import { useSyncExternalStore } from "react";
import { locales, preferredLocale, rememberLocale, type Locale } from "../routes";
import { names } from "./LanguagePicker";

const changed = "study:language-change";
let transient: Locale | undefined;
function subscribe(update: () => void) {
  function sync() {
    transient = undefined;
    update();
  }
  window.addEventListener("storage", sync);
  window.addEventListener(changed, update);
  return () => {
    window.removeEventListener("storage", sync);
    window.removeEventListener(changed, update);
  };
}
export function readingLocale() {
  return import.meta.env.DEV ? (transient ?? preferredLocale()) : "ru";
}
function choose(next: Locale) {
  rememberLocale(next);
  transient = preferredLocale() === next ? undefined : next;
  window.dispatchEvent(new Event(changed));
}
export function useReadingLocale() {
  const locale = useSyncExternalStore(subscribe, readingLocale, () => "ru" as const);
  return [locale, choose] as const;
}
export function ReadingLanguage({
  locale,
  choose,
  label,
}: {
  locale: Locale;
  choose: (value: Locale) => void;
  label: string;
}) {
  if (!import.meta.env.DEV) return null;
  return (
    <label className="public-language">
      {label}
      <select
        value={locale}
        onChange={(event) => {
          const selected = locales.find((value) => value === event.target.value);
          if (selected) choose(selected);
        }}
      >
        {locales.map((value) => (
          <option key={value} lang={value} value={value}>
            {names[value]}
          </option>
        ))}
      </select>
    </label>
  );
}
