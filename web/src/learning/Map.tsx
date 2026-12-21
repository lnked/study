import { panelText } from "../i18n/panel";
import { ui, lessonTitle } from "../i18n/study";
import { ready, pendingStage } from "./assessment";
import { ArrowRight, Check, ChevronDown, LockKeyhole, Play } from "lucide-react";
import { count, topic } from "../i18n";
import { ReadingLanguage, useReadingLocale } from "../i18n/ReadingLanguage";
import { overview, type Progress } from "./progress";
import reader from "./reader.svg";

type Props = { progress: Progress; open: (id: string) => void; busy: boolean };

export function CourseMap({ progress, open, busy }: Props) {
  const [locale, choose] = useReadingLocale();
  const { done, total, suggested, last } = overview(progress);
  const project = progress.modules
    .flatMap((m) => m.stages)
    .find((s) => s.project && s.status === "available");
  const practice = pendingStage(progress.modules.flatMap((m) => m.stages));
  const current = progress.modules.find((unit) =>
    unit.stages.some((stage) => stage.lessons.some((l) => l.id === suggested?.id)),
  );
  return (
    <>
      <div className="map-title">
        <div className="eyebrow">{panelText("Программа курса")}</div>
        <h1>{locale === "ru" ? "Программирование на Go" : ui(locale).course + " · Go"}</h1>
        <ReadingLanguage
          label={locale === "ru" ? "Язык названий тем" : ui(locale).language}
          locale={locale}
          choose={choose}
        />
      </div>
      <aside className="course-aside">
        <section className="counter">
          <div>
            {locale === "ru" ? "Общий прогресс" : ui(locale).progress}
            <strong>
              {done} {panelText("из")} {total}
            </strong>
          </div>
          <progress value={done} max={total || 1} aria-label={panelText("Пройдено этапов")} />
        </section>
        {project ? (
          <section className="bookmark">
            <img src={reader} alt="" width="100" height="100" />
            <div className="eyebrow">{panelText("Практика")}</div>
            <h2>{topic(locale, project)}</h2>
            <a className="primary" href="#project/calculator">
              {panelText("Открыть проект")} <ArrowRight size={18} />
            </a>
          </section>
        ) : practice ? (
          <section className="bookmark">
            <img src={reader} alt="" width="100" height="100" />
            <div className="eyebrow">{panelText("Практика")}</div>
            <h2>{topic(locale, practice)}</h2>
            <a className="primary" href={"#stage/" + practice.id}>
              {panelText("Перейти к задачам")} <ArrowRight size={18} />
            </a>
          </section>
        ) : (
          suggested && (
            <section className="bookmark">
              <img src={reader} alt="" width="100" height="100" />
              <div className="eyebrow">
                {suggested.completed
                  ? panelText("Повторение")
                  : last
                    ? panelText("Продолжить обучение")
                    : panelText("Первый урок")}
              </div>
              <h2>{lessonTitle(locale, suggested)}</h2>
              <button className="primary" disabled={busy} onClick={() => open(suggested.id)}>
                {suggested.completed
                  ? panelText("Повторить урок")
                  : !last
                    ? panelText("Начать курс")
                    : last.id === suggested.id
                      ? panelText("Продолжить урок")
                      : panelText("Следующий урок")}
                <ArrowRight size={18} />
              </button>
              {last && last.id !== suggested.id && (
                <button className="link" disabled={busy} onClick={() => open(last.id)}>
                  {panelText("Вернуться к уроку «")}
                  {lessonTitle(locale, last)}»
                </button>
              )}
            </section>
          )
        )}
      </aside>
      <section className="modules" aria-label={panelText("Модули")}>
        {progress.modules.map((unit, i) => (
          <details key={unit.id} open={unit === current || (!current && i === 0)}>
            <summary>
              <span className="number">{String(i + 1).padStart(2, "0")}</span>
              <span>
                {topic(locale, unit)}
                <small>{count(locale, unit.stages.length, "stage")}</small>
              </span>
              <ChevronDown size={20} />
            </summary>
            <ol>
              {unit.stages.map((s, j) => {
                const available = s.status === "available" || s.status === "completed";
                return (
                  <li key={s.id} className={s.status}>
                    <span className="marker">
                      {!available ? (
                        <LockKeyhole size={15} />
                      ) : s.status === "completed" ? (
                        <Check size={18} />
                      ) : (
                        <Play size={14} />
                      )}
                    </span>
                    <div>
                      <small>
                        {panelText("Этап")} {j + 1}
                        {available &&
                          !s.project &&
                          " · " +
                            s.lessons.filter((l) => l.completed).length +
                            panelText(" из ") +
                            s.lessons.length +
                            panelText(" уроков")}
                      </small>
                      <h3>{topic(locale, s)}</h3>
                      {available && s.project ? (
                        <a className="lesson-link" href="#project/calculator">
                          <ArrowRight size={16} />
                          {s.status === "completed"
                            ? panelText("Проект сдан")
                            : panelText("Открыть проект")}
                        </a>
                      ) : available ? (
                        s.lessons.map((l) => (
                          <button
                            key={l.id}
                            disabled={busy}
                            className="lesson-link"
                            onClick={() => open(l.id)}
                          >
                            {l.completed ? <Check size={16} /> : <ArrowRight size={16} />}
                            {lessonTitle(locale, l)}
                            {l.completed && <small>{panelText("Пройдено")}</small>}
                          </button>
                        ))
                      ) : (
                        <p>
                          {locale === "ru"
                            ? s.reason
                            : panelText(
                                s.status === "unpublished"
                                  ? "Уроки ещё не опубликованы"
                                  : "Завершите предыдущий этап",
                              )}
                        </p>
                      )}
                      {ready(s) && (
                        <a className="lesson-link" href={"#stage/" + s.id}>
                          <ArrowRight size={16} />
                          {s.status === "completed"
                            ? panelText("Итоги этапа")
                            : panelText("Задачи этапа")}
                        </a>
                      )}
                    </div>
                  </li>
                );
              })}
            </ol>
          </details>
        ))}
      </section>
    </>
  );
}
