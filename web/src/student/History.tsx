import { readingLocale } from "../i18n/ReadingLanguage";
import { panelText } from "../i18n/panel";
import { useEffect, useState } from "react";
import { diff, student, type Attempt, type HistoryPage } from "./model";
export function History({ email, title }: { email: string; title: (id: string) => string }) {
  const [pages, setPages] = useState<HistoryPage[]>([]);
  const [before, more] = useState<number>();
  const [error, fail] = useState(false);
  const [pair, set] = useState<number[]>([]);
  const [copy, edit] = useState<string>();
  useEffect(() => {
    const c = new AbortController();
    student<HistoryPage>(email, "history", { before }, c.signal)
      .then((p) => {
        if (!c.signal.aborted) setPages((prev) => [...prev, p]);
      })
      .catch(() => {
        if (!c.signal.aborted) fail(true);
      });
    return () => c.abort();
  }, [email, before]);
  const attempts = pages.flatMap((p) => p.attempts);
  const selected = attempts.filter((a) => pair.includes(a.id));
  const label = (a: Attempt) =>
    title(a.lessonId || a.stageId) +
    (a.taskId ? " · " + a.taskId + panelText(" · Вариант ") + a.variant : "");
  return (
    <>
      {error && <p role="alert">{panelText("Не удалось загрузить историю. Обновите страницу.")}</p>}
      {!pages.length && !error && <p>{panelText("Загружаем историю…")}</p>}
      {pages.length > 0 && attempts.length === 0 && (
        <p>{panelText("Отправьте первую программу на проверку. Здесь появятся ваши попытки.")}</p>
      )}
      {attempts.length > 0 && (
        <p>
          {panelText(
            "Выберите две попытки, чтобы сравнить код. Слева от строк появятся знаки − и +.",
          )}
        </p>
      )}
      {selected.length === 2 && (
        <article>
          <h2>{panelText("Сравнение решений")}</h2>
          <pre>
            {diff(selected[1].source, selected[0].source).map((line, i) => (
              <span
                key={i}
                className={line.startsWith("+") ? "added" : line.startsWith("-") ? "removed" : ""}
              >
                {line}
                {"\n"}
              </span>
            ))}
          </pre>
        </article>
      )}
      {copy !== undefined && (
        <article>
          <h2>{panelText("Копия решения")}</h2>
          <p>
            {panelText("Копия не меняет ваш черновик. Скопируйте текст перед уходом со страницы.")}
          </p>
          <textarea
            aria-label={panelText("Копия решения")}
            rows={12}
            value={copy}
            onChange={(e) => edit(e.target.value)}
          />
          <button onClick={() => edit(undefined)}>{panelText("Закрыть копию")}</button>
        </article>
      )}
      {attempts.map((a) => (
        <article key={a.id}>
          <label className="student-row">
            <input
              type="checkbox"
              checked={pair.includes(a.id)}
              onChange={(e) =>
                set(e.target.checked ? [...pair.slice(-1), a.id] : pair.filter((id) => id !== a.id))
              }
            />
            <strong>{label(a)}</strong>
          </label>
          <p>
            {new Date(a.createdAt).toLocaleString(readingLocale())} ·{" "}
            {a.correct
              ? panelText("Зачтено")
              : a.status === "ok"
                ? panelText("Проверка не пройдена")
                : a.status}{" "}
            {panelText("· Курс")} {a.version}
          </p>
          <details>
            <summary>{panelText("Посмотреть код")}</summary>
            <pre>{a.source}</pre>
            <button
              disabled={copy !== undefined}
              onClick={() => {
                edit(a.source);
                window.scrollTo(0, 0);
              }}
            >
              {panelText("Открыть копию")}
            </button>
          </details>
        </article>
      ))}
      {pages.at(-1)?.more && (
        <button
          className="link"
          disabled={before === attempts.at(-1)?.id}
          onClick={() => more(attempts.at(-1)?.id)}
        >
          {panelText("Ещё попытки")}
        </button>
      )}
    </>
  );
}
