import { readingLocale } from "./ReadingLanguage";
import type { Locale } from "../routes";
import assessment from "./assessment.json";
import lessons from "./lessons.json";
import panels from "./panel.json";

const strings: Record<string, string[]> = { ...assessment, ...panels, ...lessons };
const columns = { en: 0, es: 1, "pt-BR": 2, de: 3, fr: 4, "zh-CN": 5 };
export function panelText(source: string, locale: Locale = readingLocale()) {
  if (locale === "ru" || !Object.hasOwn(strings, source)) return source;
  return strings[source][columns[locale]] ?? source;
}
