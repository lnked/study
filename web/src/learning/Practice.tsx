import { useReadingLocale } from "../i18n/ReadingLanguage";
import { ui } from "../i18n/study";
import { localizedPractice } from "../i18n/practice";
import { useEffect, useRef, useState } from "react";
import { ArrowLeft, PencilLine } from "lucide-react";
import { checkAnswer, CourseError, type Evaluation } from "./progress";
import type { Exercise } from "./walkthrough";

export function Practice({
  id,
  exercise,
  refresh,
}: {
  id: string;
  exercise: Exercise;
  refresh: () => void;
}) {
  const [locale] = useReadingLocale();
  const t = ui(locale);
  const prompt = localizedPractice(locale, id, exercise);
  const dialog = useRef<HTMLDialogElement>(null);
  const request = useRef<AbortController | null>(null);
  const [choice, select] = useState<number>();
  const [result, setResult] = useState<Evaluation>();
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => () => request.current?.abort(), []);
  async function submit() {
    if (request.current || choice === undefined) return;
    const controller = new AbortController();
    request.current = controller;
    setBusy(true);
    setError("");
    try {
      const response = await checkAnswer(id, choice, controller.signal);
      if (!controller.signal.aborted) setResult(response);
    } catch (e) {
      if (controller.signal.aborted) return;
      if (e instanceof CourseError && e.status === 401) {
        dialog.current?.close();
        refresh();
      } else setError(e instanceof CourseError ? e.message : t.network);
    } finally {
      if (!controller.signal.aborted) {
        request.current = null;
        setBusy(false);
      }
    }
  }
  return (
    <>
      <button className="practice-open" onClick={() => dialog.current?.showModal()}>
        <PencilLine size={17} />
        {t.mini}
      </button>
      <dialog
        lang={locale}
        className="practice"
        ref={dialog}
        aria-labelledby="practice-title"
        onClose={() => {
          request.current?.abort();
          request.current = null;
          setBusy(false);
        }}
      >
        <form
          onSubmit={(event) => {
            event.preventDefault();
            void submit();
          }}
        >
          <div className="eyebrow">{t.mini}</div>
          <h2 id="practice-title">{prompt.question}</h2>
          <fieldset disabled={busy} aria-labelledby="practice-title">
            {prompt.choices.map((option, n) => (
              <label key={n}>
                <input
                  type="radio"
                  name="answer"
                  checked={choice === n}
                  onChange={() => {
                    select(n);
                    setResult(undefined);
                    setError("");
                  }}
                />
                <code>{option}</code>
              </label>
            ))}
          </fieldset>
          <p role="status">
            {result && (
              <>
                <strong>{result.correct ? t.correct : t.wrong}</strong>{" "}
                <span lang="ru">{result.feedback}</span>
              </>
            )}
          </p>
          {error && <p role="alert">{error}</p>}
          <button type="submit" className="primary" disabled={busy || choice === undefined}>
            {busy ? t.checking : t.check}
          </button>
          <button type="button" className="link" onClick={() => dialog.current?.close()}>
            <ArrowLeft size={16} />
            {t.backLesson}
          </button>
        </form>
      </dialog>
    </>
  );
}
