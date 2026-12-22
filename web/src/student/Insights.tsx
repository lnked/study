import { readingLocale } from "../i18n/ReadingLanguage";
import { topic } from "../i18n";
import { panelText } from "../i18n/panel";
import { useEffect, useState } from "react";
import { work } from "../learning/work";
import { CourseError, type CourseStage } from "../learning/progress";
import { week, type Profile } from "./model";
export type Score = { stage: string; task: string; attempts: number; correct: number };
type Stats = {
  scores: Score[];
  target: number;
  graduated: string | null;
  projects: string[];
  requiredProjects: string[];
  admin: boolean;
};
type ReviewTopic = { lesson: string; skill: string };
type Question = { prompt: string; choices: string[] };
const names: Record<string, string> = {
  calculator: "Калькулятор",
  contacts: "Контакты",
  expenses: "Учёт расходов",
  downloader: "Параллельная загрузка",
  rest: "REST API",
  backend: "API объявлений",
};
export function Insights({
  email,
  profile,
  stages,
  projects,
}: {
  email: string;
  profile: Profile;
  stages: CourseStage[];
  projects: boolean;
}) {
  const [stats, set] = useState<Stats>();
  const [message, say] = useState("");
  const [busy, wait] = useState(false);
  const [review, setReview] = useState<ReviewTopic[]>([]);
  const [attempt, setAttempt] = useState(0);
  const [exam, show] = useState<Question[]>();
  useEffect(() => {
    const c = new AbortController();
    work<Stats>(email, "stats", {}, c.signal)
      .then(set)
      .catch(() => {
        if (!c.signal.aborted) say(panelText("Не удалось получить статистику."));
      });
    return () => c.abort();
  }, [email]);
  async function send(action: string, body: object = {}) {
    wait(true);
    setReview([]);
    say("");
    try {
      if (action === "exam") show(await work<Question[]>(email, action));
      else {
        await work(email, action, body);
        set(await work<Stats>(email, "stats"));
        say(action === "goal" ? panelText("Цель сохранена") : panelText("Экзамен сдан"));
      }
    } catch (e) {
      if (action === "certificate" && e instanceof CourseError && e.status === 422) {
        const body = await e.response?.json().catch(() => null);
        if (Array.isArray(body?.review)) setReview(body.review);
        if (Array.isArray(body?.next) && body.next.length === exam?.length) {
          show(body.next);
          setAttempt((n) => n + 1);
        }
      }
      say(
        e instanceof CourseError && e.status === 422
          ? panelText("Есть ошибки. Проверьте ответы.")
          : panelText("Не удалось выполнить запрос. Обновите страницу."),
      );
    } finally {
      wait(false);
    }
  }
  if (!stats) return <p role="status">{message || panelText("Загрузка…")}</p>;
  const days = week(profile.activity, profile.settings.timezone, undefined, 35);
  const today = days.at(-1)!.count;
  const streak = activeDays(profile.activity, days.at(-1)!.date);
  const weak = stats.scores
    .filter((s) => s.attempts > s.correct && stages.some((x) => x.id === s.stage && !x.project))
    .slice(0, 4);
  const eligible =
    stages.length > 0 &&
    stages.every((s) => s.status === "completed") &&
    stats.requiredProjects?.length > 0 &&
    stats.requiredProjects.every((id) => stats.projects.includes(id));
  return (
    <>
      <p role="status">{message}</p>
      {projects ? (
        <>
          <article>
            <h2>{panelText("Практикум")}</h2>
            <p>
              {panelText(
                "Проекты открываются вместе с соответствующими этапами. Калькулятор входит в курс. Остальные пять проектов нужны для допуска к экзамену.",
              )}
            </p>
            {Object.entries(names).map(([id, name]) => {
              const stage = stages.find((s) => (id === "calculator" ? s.project : s.id === id));
              const ready = stage?.status === "completed" || stage?.status === "available";
              const done =
                id === "calculator" ? stage?.status === "completed" : stats.projects.includes(id);
              return (
                <section key={id}>
                  {ready ? (
                    <a href={id === "calculator" ? "#project/calculator" : "#workshop/" + id}>
                      {panelText(name)}
                    </a>
                  ) : (
                    <strong>{panelText(name)}</strong>
                  )}{" "}
                  <small>
                    {done
                      ? panelText("✓ Сдан")
                      : ready
                        ? panelText("Доступен")
                        : panelText("Откроется на этапе «") +
                          (stage ? topic(readingLocale(), stage) : "") +
                          "»"}
                  </small>
                </section>
              );
            })}
          </article>
          {stats.graduated ? (
            <article className="certificate">
              <h2>{panelText("Свидетельство об окончании курса Go")}</h2>
              <p>{email}</p>
              <p>{panelText("Курс study · 35 этапов, 6 проектов и итоговый экзамен")}</p>
              <p>{new Date(stats.graduated).toLocaleDateString(readingLocale())}</p>
              <button className="primary" onClick={() => window.print()}>
                {panelText("Распечатать")}
              </button>
            </article>
          ) : (
            <article>
              <h2>{panelText("Итоговый экзамен")}</h2>
              <p>
                {panelText(
                  "Завершите курс и сдайте проекты. Для получения свидетельства ответьте верно на все семь вопросов. Попытки не ограничены.",
                )}
              </p>
              {!exam ? (
                <button
                  className="primary"
                  disabled={!eligible || busy}
                  onClick={() => send("exam")}
                >
                  {panelText("Начать экзамен")}
                </button>
              ) : (
                <form
                  key={attempt}
                  onSubmit={(e) => {
                    e.preventDefault();
                    const data = new FormData(e.currentTarget);
                    void send("certificate", {
                      alternate: attempt % 2 === 1,
                      answers: exam.map((_, i) => Number(data.get(String(i)))),
                    });
                  }}
                >
                  {review.length > 0 && (
                    <div role="alert">
                      <h3>{panelText("Повторите перед следующей попыткой")}</h3>
                      <ul>
                        {review.map((item) => (
                          <li key={item.lesson}>
                            <a target="_blank" rel="noopener" href={"#read/" + item.lesson}>
                              {panelText(item.skill)}
                            </a>
                          </li>
                        ))}
                      </ul>
                    </div>
                  )}
                  {exam.map((q, i) => (
                    <fieldset key={q.prompt}>
                      <legend>
                        {q.prompt.includes("\n") ? (
                          <>
                            {panelText("Предскажите вывод")}
                            <code
                              style={{
                                whiteSpace: "pre-wrap",
                                display: "block",
                                overflowWrap: "anywhere",
                              }}
                            >
                              {q.prompt}
                            </code>
                          </>
                        ) : (
                          panelText(q.prompt)
                        )}
                      </legend>
                      {q.choices.map((_, position) => {
                        const j = (position + attempt * (1 + (i % 2))) % q.choices.length;
                        const v = q.choices[j];
                        return (
                          <label key={v}>
                            <input type="radio" name={String(i)} value={j} required />
                            {panelText(v)}
                          </label>
                        );
                      })}
                    </fieldset>
                  ))}
                  <button className="primary" disabled={busy}>
                    {panelText("Сдать экзамен")}
                  </button>
                </form>
              )}
            </article>
          )}
        </>
      ) : (
        <div className="student-grid">
          <article>
            <h2>
              {panelText("Сегодня ·")} {today} {panelText("из")} {stats.target}
            </h2>
            <p>
              {panelText("Дни подряд —")} {streak}
              {panelText(". За день учитываются завершённые уроки и действия в практике.")}
            </p>
            <div className="calendar">
              {days.map((d) => (
                <span key={d.date} data-active={d.count > 0} title={d.date + " · " + d.count}>
                  {d.date.slice(-2)}
                </span>
              ))}
            </div>
            <form
              onSubmit={(e) => {
                e.preventDefault();
                void send("goal", { target: Number(new FormData(e.currentTarget).get("goal")) });
              }}
            >
              <label>
                {panelText("Действий в день")}{" "}
                <input
                  type="number"
                  name="goal"
                  min="1"
                  max="30"
                  required
                  defaultValue={stats.target}
                />
              </label>{" "}
              <button className="link" disabled={busy}>
                {panelText("Сохранить цель")}
              </button>
            </form>
            <p>
              {today >= stats.target && panelText("✓ Цель дня ")}
              {streak >= 7 && panelText("✓ Неделя подряд ")}
              {profile.skills.length > 0 && panelText("✓ Первый этап ")}
              {stats.projects.length > 0 && panelText("✓ Автор проекта")}
            </p>
          </article>
          <article>
            <h2>{panelText("Что потренировать")}</h2>
            {weak.length === 0 && (
              <p>{panelText("Пока нет задач с ошибками. Продолжайте курс.")}</p>
            )}
            {weak.map((s) => (
              <section key={s.stage + "/" + s.task}>
                <a href={"#stage/" + s.stage + "/" + s.task}>
                  {stages.find((x) => x.id === s.stage)?.title} · {s.task}
                </a>{" "}
                <small>
                  {panelText("Успешно")} {s.correct} {panelText("из")} {s.attempts}
                </small>
              </section>
            ))}
            <p>
              <a href="#projects">{panelText("Проекты и экзамен →")}</a>
            </p>
            {stats.admin && <a href="#studio">{panelText("Редактор курса →")}</a>}
          </article>
        </div>
      )}
    </>
  );
}
export function activeDays(activity: Profile["activity"], today: string) {
  const dates = new Set(activity.filter((x) => x.count > 0).map((x) => x.date));
  let day = Date.parse(today);
  if (!dates.has(today)) day -= 86400000;
  let n = 0;
  while (Number.isFinite(day) && dates.has(new Date(day).toISOString().slice(0, 10))) {
    day -= 86400000;
    n++;
  }
  return n;
}
export function Privacy({ email }: { email: string }) {
  const [value, set] = useState("");
  const [message, say] = useState("");
  return (
    <article>
      <h2>{panelText("Данные и удаление аккаунта")}</h2>
      <p>
        {panelText(
          "На локальном сервере хранятся почта, настройки, прогресс, заметки и отправленные решения. Удаление необратимо и завершит все сеансы. Резервные копии, письма в Mailpit и локальные копии кода в браузере удаляются отдельно.",
        )}
      </p>
      <label>
        {panelText("Для удаления введите свой email")}{" "}
        <input value={value} onChange={(e) => set(e.target.value)} />
      </label>
      <button
        className="link"
        disabled={value !== email}
        onClick={async () => {
          if (!confirm(panelText("Удалить аккаунт и все результаты обучения?"))) return;
          try {
            await work(email, "erase", { confirm: value });
            location.replace("/");
          } catch {
            say(
              panelText(
                "Не удалось удалить аккаунт. Проверьте, что вы вошли в нужную учётную запись.",
              ),
            );
          }
        }}
      >
        {panelText("Удалить аккаунт")}
      </button>
      <p role="status">{message}</p>
    </article>
  );
}
