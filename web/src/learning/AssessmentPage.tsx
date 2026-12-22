import { panelText } from "../i18n/panel";
import { lessonTitle } from "../i18n/study";
import { topic } from "../i18n";
import { readingLocale, useReadingLocale } from "../i18n/ReadingLanguage";
import { SyncTask, projects } from "./Workshop";
import { useEffect, useRef, useState } from "react";
import { ArrowRight, Check, Circle, Lightbulb, Trophy } from "lucide-react";
import { attempt, fetchAssessment, type Action, type Assessment, type Task } from "./assessment";
import { CourseError, execute, type RunResult, type CourseStage } from "./progress";
import { CodePanel, EditorTabs, labels, failure } from "./CodePanel";
import { recovery, tooLarge } from "./drafts";
import "./assessment.css";

function richText(source: string) {
  return panelText(source)
    .split("`")
    .map((part, i) => (i % 2 ? <code key={i}>{part}</code> : part));
}

type Props = {
  stage: CourseStage;
  next?: CourseStage;
  initial: Assessment;
  taskId?: string;
  email: string;
  refresh: () => void;
  open: (id: string) => void;
  busy: boolean;
};
export function AssessmentPage({
  stage,
  next,
  initial,
  taskId,
  email,
  refresh,
  open,
  busy,
}: Props) {
  const [report, setReport] = useState(initial);
  const [locale] = useReadingLocale();
  const reportLocale = report.locale ?? locale;
  const variants = report.tasks.map((task) => task.id + ":" + task.variant).join(",");
  const [translationError, setTranslationError] = useState<string>();
  useEffect(() => {
    if (locale === reportLocale) return;
    const controller = new AbortController();
    fetchAssessment(stage.id, controller.signal)
      .then(({ tasks }) => {
        if (controller.signal.aborted) return;
        if (tasks.map((task) => task.id + ":" + task.variant).join(",") !== variants) {
          setTranslationError(locale);
          return;
        }
        // Switching languages must not replace a draft, variant or a recent grade.
        setReport((current) => ({
          ...current,
          locale,
          tasks: current.tasks.map((item) => {
            const text = tasks.find((t) => t.id === item.id && t.variant === item.variant);
            if (!text) return item;
            const { title, kind, feedback, prompt, requirement } = text;
            return { ...item, title, kind, feedback, prompt, requirement };
          }),
        }));
        setTranslationError(undefined);
      })
      .catch((error) => {
        if (controller.signal.aborted) return;
        if (error instanceof CourseError && error.status === 401) refresh();
        else setTranslationError(locale);
      });
    return () => controller.abort();
  }, [locale, reportLocale, stage.id, refresh, variants]);
  const warning = translationError === locale && reportLocale !== locale && (
    <p role="alert">{panelText("Не удалось загрузить курс.")}</p>
  );
  const [example, setExample] = useState<{ variant: number; text: string }>();
  const path = "#stage/" + stage.id;
  const previousCredit = report.legacy || (report.passed && report.solved < report.required);
  const task = report.tasks.find((t) => t.id === taskId);
  if (task)
    return (
      <section className="assessment playground">
        {warning}
        <a href={path} className="link">
          {panelText("← Все задачи этапа")}
        </a>
        <div className="play-header">
          <h1>{task.title}</h1>
          <span>
            {report.solved} {panelText("из")} {report.tasks.length} {panelText("решено")}
          </span>
        </div>
        {example && (
          <details className="old-solution" open>
            <summary>
              {panelText("Решение предыдущего варианта №")} {example.variant}
            </summary>
            <pre>{example.text}</pre>
            {!task.solved && <p>{panelText("Для зачёта решите новый вариант ниже.")}</p>}
          </details>
        )}
        <TaskEditor
          key={task.id + ":" + task.variant}
          {...{ email, stage, task, refresh, report }}
          update={(data, solution) => {
            if (solution) setExample({ variant: task.variant, text: solution });
            setReport(data);
          }}
        />
      </section>
    );
  return (
    <section className="assessment">
      {warning}
      <a href="#home" className="link">
        {panelText("← К карте курса")}
      </a>
      <div className="stage-head">
        <div>
          <div className="eyebrow">
            {report.passed ? panelText("Итоги этапа") : panelText("Практика")}
          </div>
          <h1>{topic(locale, stage)}</h1>
        </div>
        {report.passed && (
          <strong>
            <Trophy />
            {panelText("Этап пройден")}
          </strong>
        )}
      </div>
      {projects[stage.id] && (
        <article className="stage-result">
          <h2>{panelText("Практический проект")}</h2>
          <a className="link" href={"#workshop/" + stage.id}>
            {panelText("Открыть проект")} «{panelText(projects[stage.id])}» →
          </a>
        </article>
      )}
      {stage.id === "backend" && (
        <article className="stage-result">
          <h2>{panelText("Приёмка выпускного проекта")}</h2>
          <p>
            {panelText(
              "Зачёт в учебнике проверяет вычисления над объявлениями. Сам HTTP-сервис проверяется отдельно на компьютере.",
            )}
          </p>
          <p>
            {richText(
              "Откройте labs/README.md в проекте. Запустите `go test ./...` из папки labs, проверьте доступ к операциям записи, обработку ошибок, отмену и запуск в Docker. Приложите описание API и результаты проверок.",
            )}
          </p>
        </article>
      )}
      <div className="stage-body">
        <div className="task-list">
          {report.tasks.map((item, index) => (
            <a key={item.id} href={path + "/" + item.id}>
              <span className={item.solved ? "done" : ""}>
                {item.solved ? <Check size={18} /> : String(index + 1).padStart(2, "0")}
              </span>
              <div>
                {item.title}
                <small>
                  {taskLabel(item)} {panelText("· Вариант")} {item.variant}
                </small>
              </div>
              <ArrowRight size={17} />
            </a>
          ))}
        </div>
        <aside className="stage-result">
          <h2>
            {previousCredit
              ? panelText("Зачёт сохранён")
              : report.passed
                ? panelText("Ваш результат")
                : panelText("Условия зачёта")}
          </h2>
          {previousCredit ? (
            <p>
              {panelText(
                "Вы прошли этап по прежней программе. Новые задачи доступны для практики.",
              )}
            </p>
          ) : (
            <>
              <progress
                aria-label={panelText("Решено задач")}
                value={report.solved}
                max={report.tasks.length}
              />
              <Requirement met={true}>{panelText("Все уроки завершены")}</Requirement>
              <Requirement met={report.solved >= report.required}>
                {panelText("Решено")} {report.solved} {panelText("из")} {report.tasks.length}{" "}
                {panelText("· нужно")} {report.required}
              </Requirement>
              <Requirement met={report.independent >= 2}>
                {panelText("Самостоятельно")} {report.independent} {panelText("· нужно 2")}
              </Requirement>
              <Requirement met={report.controlPassed}>
                {panelText("Контрольная без просмотра решения")}
              </Requirement>
            </>
          )}
          {report.passed ? (
            next?.status === "available" && next.project ? (
              <a className="primary" href="#project/calculator">
                {panelText("Открыть проект")} <ArrowRight size={16} />
              </a>
            ) : next?.status === "available" && next.lessons.length ? (
              <button
                className="primary"
                disabled={busy}
                onClick={() => open((next.lessons.find((l) => !l.completed) ?? next.lessons[0]).id)}
              >
                {panelText("Следующий этап")} <ArrowRight size={16} />
              </button>
            ) : (
              <a className="link" href="#home">
                {panelText("Вернуться к программе")}
              </a>
            )
          ) : (
            <p>
              {panelText(
                "Первые три подсказки не влияют на зачёт. После просмотра решения возьмите новый вариант, чтобы решить задачу самостоятельно.",
              )}
            </p>
          )}
        </aside>
      </div>
    </section>
  );
}
function taskLabel(task: Task) {
  if (task.control)
    return task.solved ? panelText("Контрольная зачтена") : panelText("Контрольная");
  if (task.independent) return panelText("Самостоятельно");
  if (task.solved)
    return task.revealed
      ? panelText("Зачтено с решением")
      : panelText("Балл сохранён · Можно решить самостоятельно");
  return task.revealed ? panelText("Решение просмотрено") : task.kind;
}
function Requirement({ met, children }: { met: boolean; children: React.ReactNode }) {
  return (
    <div className="requirement">
      {met ? (
        <Check aria-label={panelText("Выполнено")} size={18} />
      ) : (
        <Circle aria-label={panelText("Осталось")} size={16} />
      )}
      {children}
    </div>
  );
}

function TaskEditor({
  email,
  stage,
  task,
  report,
  refresh,
  update,
}: {
  email: string;
  stage: CourseStage;
  task: Task;
  report: Assessment;
  refresh: () => void;
  update: (a: Assessment, solution?: string) => void;
}) {
  const starter = task.starter;
  const buffer = recovery(email, ["assessment", stage.id, task.id, task.variant].join("/"));
  const [source, setSource] = useState(() => buffer.read()?.source ?? starter);
  const [local, setLocal] = useState(true);
  const [tab, setTab] = useState("task");
  const [hints, setHints] = useState<string[]>([]);
  const [result, setResult] = useState<RunResult>();
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const pending = useRef<AbortController | null>(null);
  useEffect(() => () => pending.current?.abort(), []);
  const path = "#stage/" + stage.id;
  const next = report.tasks.find((item) => !item.solved && item.id !== task.id);
  const large = tooLarge(source);
  function edit(value: string) {
    setLocal(buffer.write({ source: value, version: task.variant }));
    setSource(value);
    setMessage("");
    setResult(undefined);
  }
  function stop() {
    pending.current?.abort();
    pending.current = null;
    setBusy(false);
    setMessage(panelText("Запрос отменён. Обновите итоги, чтобы проверить зачёт."));
  }
  async function send(action: Action | { kind: "run" }) {
    if (pending.current) return;
    const controller = new AbortController();
    pending.current = controller;
    const { signal } = controller;
    setBusy(true);
    setError("");
    const running = action.kind === "submit" || action.kind === "run";
    if (running) {
      setTab("console");
      setResult(undefined);
      setMessage(
        action.kind === "run" ? panelText("Запускаем программу…") : panelText("Проверяем решение…"),
      );
    }
    try {
      if (action.kind === "run") {
        const run = await execute(stage.lessons[0].id, source, "run", signal, email);
        if (!signal.aborted) {
          setResult(run);
          setMessage(panelText(labels[run.status]));
        }
        return;
      }
      const reply = await attempt(stage.id, email, task, action, signal);
      if (signal.aborted) return;
      const rotated =
        reply.assessment.tasks.find((t) => t.id === task.id)?.variant !== task.variant;
      if (reply.text && !rotated) setHints([...hints, reply.text]);
      if (reply.result) {
        const r = reply.result;
        setResult(r);
        setMessage(
          r.correct === undefined
            ? panelText(labels[r.status])
            : r.correct
              ? panelText("Задача зачтена.")
              : r.checks?.hint || panelText("Вывод отличается.") + " " + task.feedback,
        );
      }
      update(reply.assessment, rotated ? reply.text : undefined);
    } catch (e) {
      if (signal.aborted) return;
      if (e instanceof CourseError && e.status === 401) {
        refresh();
        return;
      }
      if (running) setMessage("");
      setError(
        e instanceof CourseError && e.status === 409
          ? panelText("Вариант изменился. Вернитесь к списку и откройте задачу снова.")
          : failure(e),
      );
    } finally {
      if (pending.current === controller) {
        pending.current = null;
        setBusy(false);
      }
    }
  }
  return (
    <>
      <EditorTabs {...{ tab, setTab }} />
      {error && <p role="alert">{error}</p>}
      <div className="play-grid" data-tab={tab}>
        <div className="play-task">
          <div className="eyebrow">
            {task.kind} {panelText("· Вариант")} {task.variant}
          </div>
          <p>{task.prompt}</p>
          <details>
            <summary>{panelText("Вернуться к объяснению")}</summary>
            {stage.lessons.map((l) => (
              <p key={l.id}>
                <a href={"#read/" + l.id}>{lessonTitle(readingLocale(), l)}</a>
              </p>
            ))}
          </details>
          {task.requirement && <p>{richText(task.requirement)}</p>}
          <h3>{panelText("Ожидаемый вывод")}</h3>
          <pre>{task.expected}</pre>
          {task.testCount ? (
            <section className="task-checks">
              <h3>{panelText("Как проверяем")}</h3>
              <p>
                {richText(
                  "«Запустить» выполняет ваш пример. «Проверить» сверяет вывод и вызывает `Solve` с аргументом из примера и другими числами. Всего проверок —",
                )}{" "}
                {task.testCount}.
              </p>
              <p>
                {richText(
                  "Сохраните `main` и импорт `fmt` из шаблона. Возвращайте ответ через `return`.",
                )}
              </p>
              <details>
                <summary>{panelText("Как работает Solve")}</summary>
                <p>
                  {richText(
                    "В записи `Solve(n int)` буква `n` обозначает целое число, которое программа передаст функции. При вызове `Solve(4)` внутри функции `n` равно 4.",
                  )}
                </p>
                <p>
                  {stage.id === "conditions" ? (
                    <>
                      {richText(
                        'Здесь функция возвращает строку. Например, `return fmt.Sprint("Дом ", n)` вернёт «Дом 4», а при вызове `Solve(9)` — «Дом 9».',
                      )}
                    </>
                  ) : (
                    <>
                      {richText(
                        "Например, если написать `return n + 17`, функция вернёт 21. При вызове `Solve(9)` тот же код вернёт 26.",
                      )}
                    </>
                  )}{" "}
                  {richText(
                    "Попробуйте поменять аргумент в `main` и нажать «Запустить». Перед проверкой верните исходный аргумент.",
                  )}
                </p>
                {stage.id === "types" && (
                  <p>
                    {richText(
                      "Остаток от деления на два помогает проверить чётность. Для положительного нечётного числа выражение `n % 2` равно 1, для чётного — 0.",
                    )}
                  </p>
                )}
              </details>
            </section>
          ) : (
            <p>
              {panelText("Проверяется точное совпадение вывода, включая перенос строки в конце.")}
            </p>
          )}
          <section className="hints">
            <h3>
              <Lightbulb size={18} />
              {panelText("Подсказки")}{" "}
              <small>
                {hints.length} {panelText("из 4")}
              </small>
            </h3>
            {hints.map((text, i) => (i === 3 ? <pre key={i}>{text}</pre> : <p key={i}>{text}</p>))}
            {hints.length === 3 && (
              <p>
                {task.control && !task.solved
                  ? panelText("После просмотра решения вы получите новую контрольную.")
                  : task.independent || task.control
                    ? panelText("Полученный зачёт сохранится.")
                    : panelText(
                        "После просмотра решения для самостоятельного зачёта понадобится новый вариант.",
                      )}
              </p>
            )}
            {hints.length < 4 && (
              <button
                className="link"
                disabled={busy}
                onClick={() => send({ kind: "help", level: hints.length + 1 })}
              >
                {hints.length === 3
                  ? panelText("Показать решение")
                  : hints.length
                    ? panelText("Следующая подсказка")
                    : panelText("Получить подсказку")}
              </button>
            )}
            {task.revealed && !task.control && !task.independent && (
              <>
                <p>
                  {panelText(
                    "Решение просмотрено. Можно заработать самостоятельный зачёт на другом варианте.",
                  )}
                </p>
                <button className="link" disabled={busy} onClick={() => send({ kind: "retry" })}>
                  {panelText("Взять новый вариант")}
                </button>
              </>
            )}
          </section>
        </div>
        <div className="play-work">
          <div className="draft-status">
            {large
              ? panelText("Код превышает 32 КиБ")
              : local
                ? panelText("Черновик в этой вкладке")
                : panelText("Не удалось сохранить черновик")}
          </div>
          <SyncTask
            key={stage.id + ":" + task.id + ":" + task.variant}
            stage={stage.id}
            task={task.id}
            variant={task.variant}
            email={email}
            source={source}
            edit={edit}
            disabled={busy || large}
          />
          <CodePanel
            email={email}
            ready
            reset={panelText("Вернуть шаблон")}
            initial={starter}
            {...{ source, edit, stop, message, result, busy, setTab }}
            disabled={busy || large || !source.trim()}
            start={(kind) => send(kind === "check" ? { kind: "submit", source } : { kind: "run" })}
          />
        </div>
      </div>
      <div className="stage-footer">
        {report.passed ? (
          <a className="primary" href={path}>
            {panelText("Посмотреть итоги")} <ArrowRight size={16} />
          </a>
        ) : task.solved && next ? (
          <a className="primary" href={path + "/" + next.id}>
            {panelText("Следующая задача")} <ArrowRight size={16} />
          </a>
        ) : (
          <a className="link" href={path}>
            {panelText("Условия зачёта")}
          </a>
        )}
      </div>
    </>
  );
}
