import type { Locale } from "../routes";
import { ui } from "../i18n/study";
import { LessonMark } from "../student/Student";
import { useMemo, useState } from "react";
import { ArrowLeft, ArrowRight, RotateCcw, Terminal, Braces } from "lucide-react";
import hljs from "highlight.js/lib/core";
import go from "highlight.js/lib/languages/go";
import { sessionMarker } from "../useSession";
import { describeStep, type Walkthrough } from "./walkthrough";

hljs.registerLanguage("go", go);

export function Trace({
  data,
  lessonId,
  locale = "ru",
}: {
  data: Walkthrough;
  lessonId: string;
  locale?: Locale;
}) {
  const t = ui(locale);
  const [marker] = useState(sessionMarker);
  const [index, setIndex] = useState(() => {
    const requested = Number(globalThis.location?.hash.split("/")[2]);
    if (Number.isInteger(requested) && requested >= 0 && requested < data.steps.length)
      return requested;
    const saved = marker ? window.history.state?.studyTrace : null;
    if (!saved || saved.marker !== marker || saved.lessonId !== lessonId) return 0;
    return Number.isInteger(saved.index) && saved.index >= 0 && saved.index < data.steps.length
      ? saved.index
      : 0;
  });
  const lines = useMemo(
    () =>
      data.code
        .trimEnd()
        .split("\n")
        .map((line) => hljs.highlight(line, { language: "go" }).value),
    [data.code],
  );
  const step = data.steps[index];
  const explanation = data.guide?.traceText?.[locale]?.steps[index];
  const last = data.steps.length - 1;
  function move(to: number) {
    const value = Math.max(0, Math.min(last, to));
    setIndex(value);
    if (window.location.hash.split("/").length > 2)
      window.history.replaceState(window.history.state, "", "#read/" + lessonId + "/" + value);
    if (marker && marker === sessionMarker()) {
      window.history.replaceState(
        { ...window.history.state, studyTrace: { marker, lessonId, index: value } },
        "",
      );
    }
  }
  return (
    <section
      lang={locale}
      className="trace"
      aria-label={t.tracing}
      onKeyDown={(event) => {
        if (
          event.target instanceof HTMLTextAreaElement ||
          event.altKey ||
          event.metaKey ||
          event.ctrlKey ||
          event.shiftKey
        )
          return;
        switch (event.key) {
          case "ArrowLeft":
            move(index - 1);
            break;
          case "ArrowRight":
            move(index + 1);
            break;
          case "Home":
            move(0);
            break;
          case "End":
            move(last);
            break;
          default:
            return;
        }
        event.preventDefault();
      }}
    >
      <div className="step-card">
        <div className="step-label">
          <span>
            {t.step} {index + 1} {t.of} {data.steps.length}
          </span>
          <span>
            {t.line} {step.line}
          </span>
        </div>
        <div className="step-track" aria-hidden="true">
          {data.steps.map((_, n) => (
            <span key={n} className={n <= index ? "active" : ""} />
          ))}
        </div>
        <p lang={explanation ? locale : "ru"}>{explanation ?? step.explanation}</p>
        <div
          className="trace-controls"
          role="group"
          aria-label={locale === "ru" ? "Шаги выполнения" : t.tracing}
        >
          <button aria-disabled={index === 0} onClick={() => move(index - 1)}>
            <ArrowLeft size={16} />
            {t.back}
          </button>
          <button onClick={() => move(0)}>
            <RotateCcw size={16} />
            {t.reset}
          </button>
          <button
            className="primary"
            aria-disabled={index === last}
            onClick={() => move(index + 1)}
          >
            {t.next}
            <ArrowRight size={16} />
          </button>
        </div>
        <small>{t.keys}</small>
      </div>
      <div className="simulation">
        <div className="screen">
          <div className="toolbar">
            <Braces size={16} />
            main.go
          </div>
          <code className="source" aria-label={locale === "ru" ? "Пример на Go" : "Go"}>
            {lines.map((html, n) => (
              <span
                key={n}
                className="source-line"
                aria-current={n + 1 === step.line ? "step" : undefined}
              >
                <span aria-hidden="true">{n + 1}</span>
                <span dangerouslySetInnerHTML={{ __html: html }} />
              </span>
            ))}
          </code>
          <div className="trace-output">
            <span>
              <Terminal size={16} />
              {t.output}
            </span>
            <samp>{step.output || t.empty}</samp>
          </div>
        </div>
        <div className="memory">
          <h3>{t.vars}</h3>
          {step.variables.length ? (
            <dl>
              {step.variables.map((v) => (
                <div key={v.name}>
                  <dt>{v.name}</dt>
                  <dd>{v.value}</dd>
                </div>
              ))}
            </dl>
          ) : (
            <p>{t.noVars}</p>
          )}
        </div>
      </div>
      <LessonMark lessonId={lessonId} step={index} />
      <span className="sr-only" role="status" aria-atomic="true">
        {t.step} {index + 1} {t.of} {data.steps.length}.{" "}
        {explanation ? (
          <>
            {t.line} {step.line}. {explanation} {t.vars} —{" "}
            {step.variables.map((v) => v.name + " = " + v.value).join(", ") || t.noVars}. {t.output}{" "}
            — {step.output || t.empty}
          </>
        ) : (
          <span lang="ru">{describeStep(step)}</span>
        )}
      </span>
    </section>
  );
}
