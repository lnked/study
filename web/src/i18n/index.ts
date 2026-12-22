import type { Locale } from "../routes";
import type { Stage } from "../course";
import { ru } from "./ru";
import { en } from "./en";
import { es } from "./es";
import { ptBR } from "./pt-BR";
import { de } from "./de";
import { fr } from "./fr";
import { zhCN } from "./zh-CN";

export function copy(locale: Locale) {
  return { ru, en, es, "pt-BR": ptBR, de, fr, "zh-CN": zhCN }[locale];
}

export function topic(locale: Locale, item: Stage) {
  if (locale === "ru") return item.title;
  const titles: Record<string, string> = copy(locale).topics;
  return Object.hasOwn(titles, item.id) ? titles[item.id] : item.title;
}

export function count(locale: Locale, value: number, kind: "module" | "stage") {
  const t = copy(locale);
  const plural = new Intl.PluralRules(locale).select(value);
  const suffix = plural === "one" ? "One" : plural === "few" ? "Few" : "Other";
  const label = t[`${kind}${suffix}`];
  return new Intl.NumberFormat(locale).format(value) + (locale === "zh-CN" ? "" : " ") + label;
}
