import { locales, type Locale } from "../routes";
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

const flags = { ru: "🇷🇺", en: "🇬🇧", es: "🇪🇸", "pt-BR": "🇧🇷", de: "🇩🇪", fr: "🇫🇷", "zh-CN": "🇨🇳" };
export function LanguagePicker({
  locale,
  choose,
}: {
  locale: Locale;
  choose: (locale: Locale) => void;
}) {
  const ready = useHydrated();
  return (
    <label className="public-language" title={names[locale]}>
      <span aria-hidden="true">{flags[locale]}</span>
      <span aria-hidden="true">{locale.slice(0, 2).toUpperCase()}</span>
      <select
        aria-label={copy(locale).language}
        value={locale}
        disabled={!ready}
        onChange={(event) => {
          const next = locales.find((value) => value === event.target.value);
          if (next) choose(next);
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
