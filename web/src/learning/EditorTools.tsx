import { panelText } from "../i18n/panel";
import { useEffect, useLayoutEffect, useRef, useState, type RefObject } from "react";
import { CourseError, type RunResult } from "./progress";
import { work } from "./work";

export function EditorTools({
  email,
  source,
  edit,
  scope,
  disabled,
  run,
  check,
  custom = true,
}: {
  email: string;
  source: string;
  edit: (code: string) => void;
  scope: RefObject<HTMLDivElement | null>;
  disabled: boolean;
  run: () => void;
  check: () => void;
  custom?: boolean;
}) {
  const [full, expand] = useState(false);
  const [message, report] = useState("");
  const [input, stdin] = useState("");
  const [expected, want] = useState("");
  const [result, set] = useState<RunResult>();
  const active = useRef<AbortController | null>(null);
  const [working, lock] = useState(false);
  const [previous, remember] = useState(source);
  useLayoutEffect(() => () => active.current?.abort(), [source]);
  if (previous !== source) {
    remember(source);
    set(undefined);
    report("");
    lock(false);
  }
  useEffect(() => {
    const root = scope.current;
    if (!root) return;
    const panel = root.closest(".playground") ?? root;
    panel.classList.toggle("expanded-editor", full);
    const keys = (event: KeyboardEvent) => {
      if (event.key === "Escape" && full) {
        event.preventDefault();
        expand(false);
      }
      if ((event.metaKey || event.ctrlKey) && event.key === "Enter") {
        event.preventDefault();
        event.stopPropagation();
        if (disabled || working) return;
        if (event.shiftKey) check();
        else run();
      }
    };
    panel.addEventListener("keydown", keys as EventListener, true);
    return () => {
      panel.classList.remove("expanded-editor");
      panel.removeEventListener("keydown", keys as EventListener, true);
    };
  }, [full, scope, run, check, disabled, working]);
  async function perform(format: boolean) {
    const c = new AbortController();
    active.current = c;
    lock(true);
    report("");
    set(undefined);
    try {
      if (format) {
        const reply = await work<{ source: string }>(email, "format", { logic: source }, c.signal);
        if (!c.signal.aborted) edit(reply.source);
      } else {
        const data = await work(email, "run", { logic: source, input }, c.signal);
        if (!c.signal.aborted) set(data.result);
      }
    } catch (e) {
      if (!c.signal.aborted)
        report(
          e instanceof CourseError && e.status === 422
            ? panelText("Сначала исправьте синтаксис Go.")
            : panelText("Не удалось выполнить запрос. Проверьте подключение и размер кода."),
        );
    } finally {
      if (active.current === c) lock(false);
    }
  }
  return (
    <div className="editor-tools">
      <button disabled={disabled || working} onClick={() => perform(true)}>
        gofmt
      </button>
      <button aria-pressed={full} onClick={() => expand(!full)}>
        {full ? panelText("Свернуть") : panelText("На весь экран")}
      </button>
      {custom && (
        <details>
          <summary>{panelText("Свой тест")}</summary>
          <p>
            {panelText(
              "Проверяется полный main.go. Ввод доступен через os.Stdin. На зачёт этот запуск не влияет.",
            )}
          </p>
          <label>
            {panelText("Стандартный ввод")}
            <textarea
              rows={2}
              maxLength={4096}
              disabled={working}
              value={input}
              onChange={(e) => {
                stdin(e.target.value);
                set(undefined);
              }}
            />
          </label>
          <label>
            {panelText("Ожидаемый вывод")}
            <textarea rows={2} value={expected} onChange={(e) => want(e.target.value)} />
          </label>
          <button disabled={disabled || working} onClick={() => perform(false)}>
            {panelText("Выполнить тест")}
          </button>
          {result && (
            <div role="status">
              {result.status !== "ok"
                ? panelText("Ошибка запуска")
                : result.output === expected
                  ? panelText("Тест пройден")
                  : panelText("Вывод отличается")}
              <pre>{JSON.stringify(result.output)}</pre>
            </div>
          )}
        </details>
      )}
      {working && (
        <button
          onClick={() => {
            active.current?.abort();
            lock(false);
          }}
        >
          {panelText("Отменить запрос")}
        </button>
      )}
      {message && <span role="alert">{message}</span>}
      <small>{panelText("Ctrl / ⌘ + Enter — запуск · Shift + Ctrl / ⌘ + Enter — проверка")}</small>
    </div>
  );
}
