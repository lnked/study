import { CircleUserRound, Moon, Sun } from "lucide-react";
import { useEffect, useState } from "react";
import { useHydrated } from "./Example";
import { LanguagePicker } from "./i18n/LanguagePicker";
import type { Locale } from "./routes";

const labels = {
  ru: ["Включить тёмную тему", "Включить светлую тему"],
  en: ["Switch to dark mode", "Switch to light mode"],
  es: ["Activar tema oscuro", "Activar tema claro"],
  "pt-BR": ["Ativar tema escuro", "Ativar tema claro"],
  de: ["Dunkles Design aktivieren", "Helles Design aktivieren"],
  fr: ["Activer le thème sombre", "Activer le thème clair"],
  "zh-CN": ["切换到深色模式", "切换到浅色模式"],
};

function applyTheme(dark: boolean) {
  document.documentElement.classList.toggle("study-dark", dark);
  const meta = document.querySelector<HTMLMetaElement>('meta[name="theme-color"]');
  if (meta) meta.content = dark ? "#121f20" : "#fafaf6";
}

function ThemeToggle({ locale }: { locale: Locale }) {
  const ready = useHydrated();
  const [dark, setDark] = useState(
    () =>
      typeof document !== "undefined" && document.documentElement.classList.contains("study-dark"),
  );
  useEffect(() => {
    function restore() {
      try {
        const saved = localStorage.getItem("study:theme") === "dark";
        applyTheme(saved);
        setDark(saved);
      } catch {
        // Keep the current document's choice when browser storage is blocked.
      }
    }
    function onShow(event: PageTransitionEvent) {
      if (event.persisted) restore();
    }
    function onStorage(event: StorageEvent) {
      if (!event.key || event.key === "study:theme") restore();
    }
    window.addEventListener("pageshow", onShow);
    window.addEventListener("storage", onStorage);
    return () => {
      window.removeEventListener("pageshow", onShow);
      window.removeEventListener("storage", onStorage);
    };
  }, []);
  const label = labels[locale][ready && dark ? 1 : 0];
  function toggle() {
    const next = !dark;
    setDark(next);
    applyTheme(next);
    try {
      localStorage.setItem("study:theme", next ? "dark" : "light");
    } catch {
      // The current page keeps its theme even if storage is unavailable.
    }
  }
  return (
    <button
      className="theme-toggle"
      type="button"
      disabled={!ready}
      onClick={toggle}
      title={label}
      aria-label={label}
    >
      <Moon size={19} aria-hidden="true" />
      <Sun size={20} aria-hidden="true" />
    </button>
  );
}

export function HeaderTools({
  locale,
  choose,
  account,
  onAccount,
}: {
  locale: Locale;
  choose: (locale: Locale) => void;
  account?: string;
  onAccount?: () => void;
}) {
  return (
    <div className="header-tools requires-js">
      <LanguagePicker locale={locale} choose={choose} />
      <ThemeToggle locale={locale} />
      {account && (
        <a
          className="profile-link"
          href="/login/"
          title={account}
          aria-label={account}
          onClick={onAccount}
        >
          <CircleUserRound size={22} strokeWidth={1.8} aria-hidden="true" />
        </a>
      )}
    </div>
  );
}
