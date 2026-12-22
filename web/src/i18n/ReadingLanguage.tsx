import { useSyncExternalStore } from "react";
import { preferredLocale, rememberLocale, type Locale } from "../routes";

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
  return transient ?? preferredLocale();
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
