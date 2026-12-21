import { ui, lessonTitle } from "../i18n/study";
import { topic } from "../i18n";
import { ReadingLanguage, useReadingLocale } from "../i18n/ReadingLanguage";

import { ready } from "./assessment";
import { Playground } from "./Playground";
import { ArrowLeft, ArrowRight, Check } from "lucide-react";
import { Practice } from "./Practice";
import { LessonGuide } from "./guide/Guide";
import { Trace } from "./Trace";
import "./reader.css";
import { overview, type Lesson, type Progress } from "./progress";

export function Reader({
  email,
  refresh,
  lesson,
  progress,
  complete,
  open,
  busy,
}: {
  email: string;
  refresh: () => void;
  lesson: Lesson;
  progress: Progress;
  complete: () => void;
  open: (id: string) => void;
  busy: boolean;
}) {
  const [locale, choose] = useReadingLocale();
  const t = ui(locale);
  const title = lessonTitle(locale, lesson);
  const text = locale === "ru" ? undefined : lesson.walkthrough.readingNotes?.[locale];
  const mistake = lesson.walkthrough.guide?.traceText?.[locale]?.mistake;
  const stage = progress.modules
    .flatMap((m) => m.stages)
    .find((s) => s.lessons.some((l) => l.id === lesson.id));
  const { next } = overview(progress);
  return (
    <>
      <section lang={locale} className="reader">
        <a href="#home" className="link">
          <ArrowLeft size={17} />
          {t.map}
        </a>
        <div className="eyebrow">{stage && topic(locale, stage)}</div>
        <h1>{title}</h1>
        <ReadingLanguage
          label={locale === "ru" ? "Язык объяснения" : t.language}
          locale={locale}
          choose={choose}
        />
        <p className="intro" lang={text ? locale : "ru"}>
          {text ?? lesson.text}
        </p>
        {locale !== "ru" && <small>{t.partial}</small>}
        <Playground
          email={email}
          title={title}
          expected={lesson.walkthrough.steps.at(-1)!.output}
          id={lesson.id}
          initial={lesson.walkthrough.code}
          refresh={refresh}
        />
      </section>
      <Trace locale={locale} lessonId={lesson.id} data={lesson.walkthrough} />
      {lesson.walkthrough.guide && (
        <LessonGuide locale={locale} key={lesson.id} guide={lesson.walkthrough.guide} />
      )}
      <section lang={locale} className="lesson-bottom">
        <div className="mistake">
          <h3>{t.mistake}</h3>
          <p lang={mistake ? locale : "ru"}>{mistake ?? lesson.walkthrough.mistake}</p>
        </div>
        <div className="lesson-actions">
          <Practice id={lesson.id} exercise={lesson.walkthrough.exercise} refresh={refresh} />
          {lesson.completed ? (
            <div className="finished">
              <span>
                <Check size={18} />
                {t.done}
              </span>
              {stage && ready(stage) && stage.status === "available" ? (
                <a className="primary" href={"#stage/" + stage.id}>
                  {t.toTasks} <ArrowRight size={17} />
                </a>
              ) : next ? (
                <button className="primary" disabled={busy} onClick={() => open(next.id)}>
                  {t.nextLesson}
                  <ArrowRight size={18} />
                </button>
              ) : (
                <a className="primary" href="#home">
                  {t.program}
                </a>
              )}
            </div>
          ) : (
            <button className="primary" disabled={busy} onClick={complete}>
              {t.complete}
              <Check size={17} />
            </button>
          )}
        </div>
      </section>
      <aside lang={locale} className="lesson-nav">
        <h2>{t.inStage}</h2>
        {stage?.lessons.map((l) => (
          <button
            key={l.id}
            className="lesson-link"
            aria-current={lesson.id === l.id ? "step" : undefined}
            disabled={busy || l.id === lesson.id}
            onClick={() => open(l.id)}
          >
            {l.completed ? <Check size={16} /> : <ArrowRight size={16} />}
            {lessonTitle(locale, l)}
          </button>
        ))}
        {stage && ready(stage) && (
          <a className="lesson-link" href={"#stage/" + stage.id}>
            {stage.status === "completed" ? t.results : t.stageTasks}
          </a>
        )}
      </aside>
    </>
  );
}
