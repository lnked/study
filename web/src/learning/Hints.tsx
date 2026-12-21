import { useReadingLocale } from "../i18n/ReadingLanguage";
import { ui } from "../i18n/study";
import { useEffect, useRef, useState } from "react";
import { Lightbulb } from "lucide-react";
import { hint } from "./drafts";
import { CourseError } from "./progress";

export function Hints({ id, email, refresh }: { id: string; email: string; refresh: () => void }) {
  const [locale] = useReadingLocale();
  const t = ui(locale);
  const [items, setItems] = useState<string[]>([]);
  const [error, setError] = useState(false);
  const [busy, setBusy] = useState(false);
  const pending = useRef<AbortController | null>(null);
  useEffect(() => () => pending.current?.abort(), []);
  async function next() {
    if (pending.current || items.length >= 4) return;
    const controller = new AbortController();
    pending.current = controller;
    setBusy(true);
    setError(false);
    try {
      const text = await hint(email, id, items.length + 1, controller.signal);
      if (!controller.signal.aborted) setItems([...items, text]);
    } catch (e) {
      if (controller.signal.aborted) return;
      if (e instanceof CourseError && [401, 403].includes(e.status)) refresh();
      else setError(true);
    } finally {
      pending.current = null;
      setBusy(false);
    }
  }
  return (
    <section lang={locale} className="hints">
      <h3>
        <Lightbulb size={18} /> {t.hints}{" "}
        <small>
          {items.length} {t.of} 4
        </small>
      </h3>
      <div aria-live="polite">
        {items.map((text, i) => (i === 3 ? <pre key={i}>{text}</pre> : <p key={i}>{text}</p>))}
      </div>
      {error && <p role="alert">{t.failedHint}</p>}
      {items.length === 3 && <p>{t.disclose}</p>}
      {items.length < 4 && (
        <button className="link" disabled={busy} onClick={next}>
          {[t.hint, t.nextHint, t.nextHint, t.solution][items.length]}
        </button>
      )}
    </section>
  );
}
