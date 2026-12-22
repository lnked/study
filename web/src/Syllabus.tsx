import { ChevronDown, LockKeyhole, RefreshCw, ArrowUpRight } from "lucide-react";
import type { CourseState } from "./course";
import { copy, count, topic } from "./i18n";
import { navigationURL, type Locale } from "./routes";

export function Syllabus({
  state,
  retry,
  locale = "ru",
}: {
  state: CourseState;
  retry: () => void;
  locale?: Locale;
}) {
  const t = copy(locale);
  return (
    <section className="panel" id="program" tabIndex={-1}>
      <h2>{t.syllabus}</h2>
      <div aria-live="polite">
        {state.status === "loading" && (
          <>
            <p className="requires-js">{t.loading}</p>
            <noscript>{t.enable}</noscript>
          </>
        )}
        {state.status === "error" && (
          <>
            <p>{t.error}</p>
            <button className="link" onClick={retry}>
              <RefreshCw size={16} />
              {t.retry}
            </button>
          </>
        )}
        {state.status === "ready" &&
          (state.course.modules.length === 0 ? (
            <p>{t.empty}</p>
          ) : (
            state.course.modules.map((unit, i) => (
              <details key={unit.id}>
                <summary>
                  <span className="number">{String(i + 1).padStart(2, "0")}</span>
                  <span>
                    {topic(locale, unit)}
                    <small>{count(locale, unit.stages.length, "stage")}</small>
                  </span>
                  <ChevronDown size={18} />
                </summary>
                <ol>
                  {unit.stages.map((stage) => (
                    <li key={stage.id}>
                      {stage.id === "intro" ? (
                        <a href={navigationURL(locale, true)}>
                          {topic(locale, stage)}
                          <ArrowUpRight size={16} />
                        </a>
                      ) : (
                        <>
                          <LockKeyhole size={13} aria-label={t.locked} />
                          {topic(locale, stage)}
                        </>
                      )}
                    </li>
                  ))}
                </ol>
              </details>
            ))
          ))}
      </div>
    </section>
  );
}
