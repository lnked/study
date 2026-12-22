import { panelText } from "../i18n/panel";
import { Suspense, useEffect, useRef, useState } from "react";
import { EditorTabs, GoEditor, labels, failure } from "./CodePanel";
import { EditorTools } from "./EditorTools";
import { work, type Document, type Project, type WorkResult } from "./work";
import { CourseError } from "./progress";

export const projects: Record<string, string> = {
  contacts: "Книга контактов",
  expenses: "Трекер расходов",
  downloader: "Конкурентный загрузчик",
  rest: "REST API каталога",
  backend: "Доска объявлений",
};
export function Workshop({ stage, email }: { stage: string; email: string }) {
  const [loading, setLoading] = useState(true);
  const [p, load] = useState<Project>();
  const [doc, save] = useState<Document>();
  const [file, select] = useState<"main" | "model" | "logic">("logic");
  const [input, stdin] = useState("");
  const [tab, go] = useState("task");
  const [error, warn] = useState("");
  const [status, say] = useState("");
  const [out, show] = useState<WorkResult>();
  const active = useRef<AbortController | null>(null);
  const scope = useRef<HTMLDivElement>(null);
  const [busy, lock] = useState(false);
  const [attempt, retry] = useState(0);
  useEffect(() => {
    const c = new AbortController();
    work(email, "load", { stage }, c.signal)
      .then(({ document: d, project }) => {
        if (!project || c.signal.aborted) return;
        load(project);
        stdin(project.example);
        save(d.revision ? d : { ...d, logic: project.logic, model: project.model });
        warn("");
        say(
          d.passed
            ? panelText("Зачёт сохранён. Чтобы проверить текущий код, сдайте проект ещё раз.")
            : "",
        );
      })
      .catch((e) => {
        if (!c.signal.aborted) warn(failure(e));
      })
      .finally(() => {
        if (!c.signal.aborted) setLoading(false);
      });
    return () => {
      c.abort();
      active.current?.abort();
    };
  }, [stage, email, attempt]);
  function reloadProject() {
    if (
      doc &&
      !window.confirm(
        panelText("Заменить оба файла версией с сервера? Несохранённые изменения будут потеряны."),
      )
    )
      return;
    setLoading(true);
    warn("");
    show(undefined);
    retry(attempt + 1);
  }
  if (loading) return <p role="status">{panelText("Открываем проект…")}</p>;
  if (!p || !doc)
    return (
      <p role="alert">
        {error || panelText("Проект недоступен.")}{" "}
        <button className="link" onClick={reloadProject}>
          {panelText("Повторить загрузку")}
        </button>
      </p>
    );
  async function send(action: "run" | "check" | "save") {
    if (active.current || !doc) return;
    const c = new AbortController();
    active.current = c;
    lock(true);
    warn("");
    show(undefined);
    if (action !== "save") go("console");
    say(action === "save" ? panelText("Сохраняем…") : panelText("Запускаем…"));
    try {
      const { model, logic, revision } = doc;
      const data = await work(
        email,
        action,
        { model, logic, revision, stage, input: action === "run" ? input : undefined },
        c.signal,
      );
      if (c.signal.aborted) return;
      if (action !== "run") save(data.document);
      show(data);
      say(
        action === "save"
          ? panelText("Сохранено")
          : data.result?.status !== "ok"
            ? labels[data.result!.status]
            : action === "check"
              ? data.checks?.length && data.checks.every(Boolean)
                ? panelText("Проект сдан")
                : panelText("Пройдены не все проверки")
              : panelText("Программа завершена"),
      );
    } catch (e) {
      if (!c.signal.aborted) {
        say("");
        warn(
          e instanceof CourseError && e.status === 409
            ? panelText(
                "Версия на сервере изменилась. Скопируйте свой код перед загрузкой новой версии.",
              )
            : failure(e),
        );
      }
    } finally {
      if (active.current === c) {
        active.current = null;
        lock(false);
      }
    }
  }
  const src = file === "main" ? p.main : doc[file];
  function edit(value: string) {
    if (file !== "main" && doc) {
      save({ ...doc, [file]: value });
      say(panelText("Есть несохранённые изменения"));
      show(undefined);
    }
  }
  return (
    <section className="assessment playground workshop">
      <a className="link" href="#home">
        {panelText("← К карте курса")}
      </a>
      <h1>{panelText(p.title)}</h1>
      <EditorTabs tab={tab} setTab={go} />
      {error && (
        <p role="alert">
          {error}{" "}
          <button className="link" onClick={reloadProject} disabled={busy}>
            {panelText("Загрузить с сервера")}
          </button>
        </p>
      )}
      <div className="play-grid" data-tab={tab}>
        <div className="play-task">
          <h2>{panelText("План проекта")}</h2>
          <ol>
            {p.steps.map((s) => (
              <li key={s}>{panelText(s)}</li>
            ))}
          </ol>
          <h3>{panelText("Пример ввода")}</h3>
          <pre>{p.example}</pre>
          <h3>{panelText("Результат")}</h3>
          <pre>{p.output}</pre>
          <p>
            {panelText(
              "Все проверки проекта независимы от зачёта этапа. Для итогового экзамена нужно сдать пять проектов.",
            )}
          </p>
        </div>
        <div className="play-work">
          <div className="screen" ref={scope}>
            <div className="toolbar">
              {(["main", "model", "logic"] as const).map((f) => (
                <button
                  key={f}
                  disabled={busy}
                  aria-pressed={file === f}
                  onClick={() => {
                    select(f);
                    go("code");
                  }}
                >
                  {f}.go
                </button>
              ))}
            </div>
            <EditorTools
              key={file}
              {...{ email, edit, scope }}
              source={src}
              disabled={file === "main" || busy}
              run={() => send("run")}
              check={() => send("check")}
              custom={false}
            />
            <div className="play-code">
              {file === "main" && <p>{panelText("Точка входа · только чтение")}</p>}
              <Suspense fallback={panelText("Открываем редактор…")}>
                <GoEditor
                  filename={file + ".go"}
                  key={file}
                  ref={null}
                  source={src}
                  onEdit={edit}
                  locked={busy || file === "main"}
                  diagnostic={
                    out?.result?.status === "compile_error" ? out.result.output : undefined
                  }
                />
              </Suspense>
            </div>
            <div role="status" className="play-output">
              <strong>{status || panelText("Консоль")}</strong>
              {out?.result?.output && <pre>{out.result.output}</pre>}
              {out?.checks && (
                <ol>
                  {out.checks.map((ok, i) => (
                    <li key={i}>
                      {ok ? "✓" : "×"} {panelText("Проверка")} {i + 1}
                    </li>
                  ))}
                </ol>
              )}
            </div>
          </div>
          <label>
            {panelText("Ввод программы")}
            <textarea
              rows={3}
              disabled={busy}
              value={input}
              onChange={(e) => stdin(e.target.value)}
            />
          </label>
          <div className="play-actions">
            {busy ? (
              <button
                onClick={() => {
                  active.current?.abort();
                  active.current = null;
                  lock(false);
                  say(panelText("Запрос отменён"));
                }}
              >
                {panelText("Остановить")}
              </button>
            ) : (
              <>
                <button className="primary" onClick={() => send("run")}>
                  {panelText("Запустить")}
                </button>
                <button className="link" onClick={() => send("save")}>
                  {panelText("Сохранить")}
                </button>
                <button className="link" onClick={() => send("check")}>
                  {panelText("Сдать проект")}
                </button>
              </>
            )}
          </div>
        </div>
      </div>
    </section>
  );
}

export function SyncTask({
  stage,
  task,
  variant,
  email,
  source,
  edit,
  disabled,
}: {
  stage: string;
  task: string;
  variant: number;
  email: string;
  source: string;
  edit: (source: string) => void;
  disabled: boolean;
}) {
  const [remote, set] = useState<Document>();
  const [note, say] = useState("");
  const [pending, busy] = useState(false);
  const [attempt, reload] = useState(0);
  const saving = useRef<AbortController | null>(null);
  useEffect(() => {
    const c = new AbortController();
    work(email, "load", { stage, task, variant }, c.signal)
      .then((data) => {
        if (!c.signal.aborted) {
          set(data.document);
          say("");
        }
      })
      .catch(() => {
        if (!c.signal.aborted) say(panelText("Нет связи с сервером."));
      });
    return () => {
      c.abort();
      saving.current?.abort();
    };
  }, [email, stage, task, variant, attempt]);
  async function push() {
    if (!remote) return;
    const c = new AbortController();
    saving.current = c;
    busy(true);
    try {
      const data = await work(
        email,
        "save",
        { stage, task, variant, logic: source, revision: remote.revision },
        c.signal,
      );
      if (!c.signal.aborted) {
        set(data.document);
        say("");
      }
    } catch (e) {
      if (!c.signal.aborted)
        say(
          e instanceof CourseError && e.status === 409
            ? panelText("Есть более свежая версия. Обновите копию для сравнения.")
            : panelText("Сохранение не удалось."),
        );
    } finally {
      if (!c.signal.aborted) busy(false);
    }
  }
  return (
    <div className="sync-task">
      {remote &&
        (remote.revision > 0 && remote.logic === source ? (
          <small>{panelText("Сохранено в аккаунте")}</small>
        ) : (
          <button className="link" disabled={disabled || pending} onClick={push}>
            {panelText("Сохранить в аккаунте")}
          </button>
        ))}
      {remote && remote.revision > 0 && source !== remote.logic && (
        <details>
          <summary>{panelText("Версия из аккаунта")}</summary>
          <pre>{remote.logic}</pre>
          <button
            className="link"
            disabled={disabled || pending}
            onClick={() => edit(remote.logic)}
          >
            {panelText("Заменить код в редакторе")}
          </button>
        </details>
      )}
      {note && (
        <span role="alert">
          {note}{" "}
          <button className="link" onClick={() => reload(attempt + 1)}>
            {panelText("Обновить копию")}
          </button>
        </span>
      )}
    </div>
  );
}
