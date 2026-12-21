import { panelText } from "../i18n/panel";
import {
  Exercises,
  StudentExercisePanel,
  type Exercise as CodingExercise,
  type StudentExercise,
} from "./Exercises";
import { useEffect, useState } from "react";
import { locales, type Locale } from "../routes";
import { useReadingLocale } from "../i18n/ReadingLanguage";
import { work } from "../learning/work";
import { CourseError } from "../learning/progress";
import type { Score } from "./Insights";
const blank = { text: "", question: "", answer: "", explanation: "" };
type Material = typeof blank & { exercises?: CodingExercise[] };
type Edition = { material: Material; revision: number; published: boolean };
type Data = { original: string; versions: Edition[]; scores: Score[] };
type Extra = {
  exercises?: StudentExercise[];
  text?: string;
  question?: string;
  correct?: boolean;
  explanation?: string;
  revision?: number;
};
export function Studio({ email }: { email: string }) {
  const [lessons, set] = useState<{ id: string; title: string }[]>([]);
  const [error, say] = useState("");
  useEffect(() => {
    const c = new AbortController();
    work<typeof lessons>(email, "studio", { locale: "ru" }, c.signal)
      .then(set)
      .catch((e) => {
        if (!c.signal.aborted)
          say(
            e instanceof CourseError && e.status === 403
              ? panelText("Нет доступа к редактору.")
              : panelText("Не удалось получить оглавление."),
          );
      });
    return () => c.abort();
  }, [email]);
  const [selected, select] = useState("");
  const lesson = selected || lessons[0]?.id;
  const [locale, choose] = useState<Locale>("ru");
  if (!lesson) return <p role="status">{error || panelText("Открываем редактор…")}</p>;
  return (
    <>
      <label>
        {panelText("Урок")}
        <select value={lesson} onChange={(e) => select(e.target.value)}>
          {lessons.map((l) => (
            <option key={l.id} value={l.id}>
              {l.title}
            </option>
          ))}
        </select>
      </label>
      <label>
        {panelText("Язык дополнения")}
        <select value={locale} onChange={(e) => choose(e.target.value as Locale)}>
          {locales.map((l) => (
            <option key={l}>{l}</option>
          ))}
        </select>
      </label>
      {lesson && <Editor key={lesson + locale} {...{ email, lesson, locale }} />}
    </>
  );
}
type Props = { email: string; lesson: string; locale: Locale };
function Editor({ email, lesson, locale }: Props) {
  const [data, set] = useState<Data>();
  const [material, edit] = useState<Material>(blank);
  const [message, say] = useState("");
  const [busy, wait] = useState(false);
  useEffect(() => {
    const c = new AbortController();
    work<Data>(email, "studio", { lesson, locale }, c.signal)
      .then((d) => {
        set(d);
        edit(d.versions[0]?.material ?? blank);
      })
      .catch((e) => {
        if (!c.signal.aborted)
          say(
            e instanceof CourseError && e.status === 403
              ? panelText("Нет доступа к редактору.")
              : panelText("Не удалось открыть материал."),
          );
      });
    return () => c.abort();
  }, [email, lesson, locale]);
  async function save(published: boolean) {
    wait(true);
    try {
      set(
        await work<Data>(email, "studio", {
          lesson,
          locale,
          edition: { material, revision: data?.versions[0]?.revision ?? 0, published },
        }),
      );
      say(published ? panelText("Опубликовано") : panelText("Черновик сохранён"));
    } catch (e) {
      say(
        e instanceof CourseError && e.status === 409
          ? panelText("Версия устарела. Скопируйте изменения перед обновлением страницы.")
          : panelText(
              "Проверьте размер полей и ответ на вопрос. Для публикации у каждой задачи нужны название, условие и эталон, проходящий все тесты.",
            ),
      );
    } finally {
      wait(false);
    }
  }
  return (
    <>
      <p role="status">{message}</p>
      {data && (
        <>
          <div className="student-grid">
            <article>
              <h2>{panelText("Дополнение к уроку")}</h2>
              <p>{panelText("Чтобы снять материал с публикации, опубликуйте пустую версию.")}</p>
              {(["text", "question", "answer", "explanation"] as const).map((field, i) => (
                <label key={field}>
                  {
                    [
                      panelText("Текст"),
                      panelText("Задача"),
                      panelText("Точный ответ"),
                      panelText("Пояснение после ответа"),
                    ][i]
                  }
                  <textarea
                    disabled={busy}
                    rows={i === 0 ? 8 : 2}
                    value={material[field]}
                    onChange={(e) => edit({ ...material, [field]: e.target.value })}
                  />
                </label>
              ))}
              <Exercises
                items={material.exercises ?? []}
                change={(exercises) => edit({ ...material, exercises })}
                disabled={busy}
              />
              <div className="student-row">
                <button disabled={busy} className="link" onClick={() => save(false)}>
                  {panelText("Сохранить черновик")}
                </button>
                <button disabled={busy} className="primary" onClick={() => save(true)}>
                  {panelText("Опубликовать")}
                </button>
              </div>
            </article>
            <div>
              <article>
                <h2>{panelText("Предпросмотр")}</h2>
                <details>
                  <summary>{panelText("Исходный текст урока")}</summary>
                  {data.original}
                </details>
                <div className="edition">{material.text}</div>
                <strong>{material.question}</strong>
                {material.exercises?.map((x, i) => (
                  <section key={i}>
                    <strong>{x.title}</strong>
                    <p>{x.prompt}</p>
                    <pre>{x.starter}</pre>
                  </section>
                ))}
                <details>
                  <summary>{panelText("После ответа")}</summary>
                  {material.explanation}
                </details>
              </article>
              <article>
                <h2>{panelText("Последние версии")}</h2>
                {data.versions.map((v) => (
                  <section key={v.revision}>
                    № {v.revision} · {v.published ? panelText("Публикация") : panelText("Черновик")}{" "}
                    <button className="link" disabled={busy} onClick={() => edit(v.material)}>
                      {panelText("Взять за основу")}
                    </button>
                  </section>
                ))}
              </article>
            </div>
          </div>
          <article>
            <h2>{panelText("Практика по курсу")}</h2>
            {data.scores.map((s) => (
              <section key={s.stage + "/" + s.task}>
                {s.stage} · {s.task} {panelText("— успешно")} {s.correct} {panelText("из")}{" "}
                {s.attempts}
                {panelText(", ошибок")} {s.attempts - s.correct}
              </section>
            ))}
          </article>
        </>
      )}
    </>
  );
}
export function Supplement({ email, lesson }: Omit<Props, "locale">) {
  const [locale] = useReadingLocale();
  return <Exercise key={lesson + locale} {...{ email, lesson, locale }} />;
}
function Exercise({ email, lesson, locale }: Props) {
  const [extra, set] = useState<Extra>();
  const [message, say] = useState("");
  useEffect(() => {
    const c = new AbortController();
    work<Extra>(email, "supplement", { lesson, locale }, c.signal)
      .then(set)
      .catch(() => {
        if (!c.signal.aborted) say(panelText("Не удалось загрузить дополнение к уроку."));
      });
    return () => c.abort();
  }, [email, lesson, locale]);
  if (!extra?.text && !extra?.question && !extra?.exercises?.length)
    return message ? <p role="status">{message}</p> : null;
  return (
    <section className="edition">
      <h2>{panelText("Дополнение к уроку")}</h2>
      <p>{extra.text}</p>
      {extra.question && (
        <form
          onSubmit={async (e) => {
            e.preventDefault();
            const input = new FormData(e.currentTarget).get("input");
            try {
              set(
                await work<Extra>(email, "supplement", {
                  lesson,
                  locale,
                  input,
                  revision: extra.revision,
                }),
              );
              say("");
            } catch {
              say(panelText("Обновите урок и повторите попытку."));
            }
          }}
        >
          <label>
            {extra.question} <textarea rows={3} name="input" required maxLength={500} />
          </label>{" "}
          <button className="link">{panelText("Проверить ответ")}</button>
          <p role="status">
            {message ||
              (extra.correct !== undefined &&
                (extra.correct ? panelText("Верно. ") : panelText("Попробуйте ещё раз. ")) +
                  extra.explanation)}
          </p>
        </form>
      )}
      {extra.exercises?.map((item, index) => (
        <StudentExercisePanel
          key={extra.revision + "-" + index}
          {...{ email, lesson, locale, index, item }}
          revision={extra.revision!}
        />
      ))}
    </section>
  );
}
