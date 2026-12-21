import { panelText } from "../i18n/panel";
import { lazy, Suspense, useRef } from "react";
import { Play, Square, Check, RotateCcw } from "lucide-react";
import { CourseError, type RunResult } from "./progress";
import { EditorTools } from "./EditorTools";
import { Output } from "./Output";
import { PlainEditor } from "./PlainEditor";
import type { Navigation } from "./GoEditor";
export const GoEditor = lazy(() => import("./GoEditor").catch(() => ({ default: PlainEditor })));
export const labels = {
  ok: "Программа завершена",
  compile_error: "Ошибка компиляции",
  runtime_error: "Ошибка выполнения",
  timeout: "Время вышло. Проверьте, завершается ли цикл.",
  output_limit: "Вывод превысил 16 КиБ. Сократите число сообщений.",
};

export function failure(e: unknown) {
  if (e instanceof CourseError) {
    if (e.status === 429)
      return panelText("Очередь заполнена. Повторите запуск через несколько секунд.");
    if (e.status === 503)
      return panelText("Среда запуска недоступна. Код не будет запущен вне неё.");
    return e.message;
  }
  return panelText("Не удалось получить результат. Проверьте соединение.");
}

export function CodePanel({
  email,
  ready,
  reset,
  busy,
  source,
  initial,
  edit,
  result,
  message,
  setTab,
  disabled,
  start,
  stop,
}: {
  email: string;
  ready: boolean;
  reset: string;
  busy: boolean;
  source: string;
  initial: string;
  edit: (source: string) => void;
  result?: RunResult;
  message: string;
  setTab: (tab: string) => void;
  disabled: boolean;
  start: (action: "run" | "check") => void;
  stop: () => void;
}) {
  const scope = useRef<HTMLDivElement>(null);
  const editor = useRef<Navigation>(null);
  return (
    <>
      {" "}
      <div className="screen" ref={scope}>
        <EditorTools
          email={email}
          scope={scope}
          source={source}
          edit={edit}
          disabled={disabled || busy || !ready}
          run={() => start("run")}
          check={() => start("check")}
        />
        <div className="play-code">
          <div className="toolbar">
            main.go
            <button disabled={busy || !ready || source === initial} onClick={() => edit(initial)}>
              <RotateCcw size={14} />
              {reset}
            </button>
          </div>
          {ready && (
            <Suspense fallback={<p>{panelText("Загружаем редактор…")}</p>}>
              <GoEditor
                diagnostic={result?.status === "compile_error" ? result.output : undefined}
                ref={editor}
                source={source}
                onEdit={edit}
                locked={busy}
              />
            </Suspense>
          )}
        </div>
        <Output
          source={source}
          message={message}
          result={result}
          jump={(line) => {
            setTab("code");
            requestAnimationFrame(() => editor.current?.jump(line));
          }}
        />
      </div>
      <div className="play-actions">
        {busy ? (
          <button className="stop" onClick={stop}>
            <Square size={15} />
            {panelText("Остановить")}
          </button>
        ) : (
          <>
            <button className="primary" disabled={disabled} onClick={() => start("run")}>
              <Play size={16} />
              {panelText("Запустить")}
            </button>
            <button className="link" disabled={disabled} onClick={() => start("check")}>
              <Check size={17} />
              {panelText("Проверить")}
            </button>
          </>
        )}
      </div>
    </>
  );
}
export function EditorTabs({ tab, setTab }: { tab: string; setTab: (tab: string) => void }) {
  return (
    <div className="play-tabs">
      {[
        ["task", panelText("Задание")],
        ["code", panelText("Код")],
        ["console", panelText("Консоль")],
      ].map(([key, name]) => (
        <button key={key} aria-pressed={tab === key} onClick={() => setTab(key)}>
          {name}
        </button>
      ))}
    </div>
  );
}
