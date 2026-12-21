import { panelText } from "../i18n/panel";
import { Suspense, useCallback, useEffect, useRef, useState } from "react";
import { ArrowLeft, Check, Circle, FileCode2, LockKeyhole, Play, Square } from "lucide-react";
import { GoEditor, labels, failure } from "./CodePanel";
import { type Draft, tooLarge } from "./drafts";
import { CourseError } from "./progress";
import { isProjectSource, projectRequest, unpack, type Project } from "./project";
import { useDraft } from "./useDraft";
import type { Navigation } from "./GoEditor";
import "./calculator.css";

const names = { calc: "calc/calc.go", parse: "calc/parse.go", main: "main.go", mod: "go.mod" };
type FileName = keyof typeof names;
const messages = {
  loading: "Открываем проект…",
  pending: "Сохраняем…",
  ready: "Стартовые файлы",
  saved: "Сохранено",
  large: "Размер проекта превышает 32 КиБ",
  offline: "Нет связи с сервером",
  conflict: "Файлы изменились на другом устройстве",
};
export function Calculator({ email, refresh }: { email: string; refresh: () => void }) {
  const [snapshot, setSnapshot] = useState<Project>();
  const api = useCallback(
    async (signal: AbortSignal, draft?: Draft) => {
      const data = await projectRequest(
        email,
        draft ? { kind: "save", source: draft.source, version: draft.version } : { kind: "read" },
        AbortSignal.any([signal, AbortSignal.timeout(12000)]),
      );
      if (!signal.aborted) setSnapshot(data);
      return { source: data.source, version: data.version };
    },
    [email],
  );
  const { draft, edit, resolve, retry } = useDraft(
    email,
    "project/calculator",
    "",
    refresh,
    true,
    api,
    isProjectSource,
  );
  const [active, select] = useState<FileName>("calc");
  const [tab, setTab] = useState("code");
  const [input, setInput] = useState("12 + 3\n9 / 0");
  const [output, setOutput] = useState("");
  const [notice, setNotice] = useState("");
  const [busy, setBusy] = useState(false);
  const pending = useRef<AbortController | null>(null);
  const editor = useRef<Navigation>(null);
  useEffect(() => () => pending.current?.abort(), []);
  const files = unpack(draft.source);
  const remote = unpack(draft.remote?.source ?? "");
  const synced =
    snapshot && snapshot.source === draft.source && ["saved", "ready"].includes(draft.status);
  const available = !!synced && !busy && !!files;
  const checks = snapshot?.checks ?? [];
  const count = synced ? checks.filter((item) => item.passed).length : 0;
  const readonly = active === "main" || active === "mod";
  const inputTooLong = new TextEncoder().encode(input).length > 4096;
  const diagnostic = output.match(/^(?:\.\/|\/work\/)?calc\/(calc|parse)\.go:(\d+):/m);
  function stop() {
    pending.current?.abort();
    pending.current = null;
    setBusy(false);
    setNotice(panelText("Запрос отменён. Обновите проект, чтобы проверить результат."));
  }
  async function start(kind: "run" | "submit") {
    if (!available || !snapshot || pending.current) return;
    const controller = new AbortController();
    pending.current = controller;
    setBusy(true);
    setOutput("");
    setNotice(kind === "run" ? panelText("Запускаем…") : panelText("Проверяем проект…"));
    try {
      const version = snapshot.version;
      const result = await projectRequest(
        email,
        kind === "run" ? { kind, version, input } : { kind, version },
        controller.signal,
      );
      if (controller.signal.aborted) return;
      setSnapshot(result);
      setOutput(result.output ?? "");
      setNotice(
        result.status === "ok" && kind === "submit"
          ? result.checks.every((c) => c.passed)
            ? panelText("Все проверки пройдены. Проект сдан!")
            : panelText("Проверьте пункты без галочек.")
          : labels[result.status!],
      );
    } catch (e) {
      if (controller.signal.aborted) return;
      if (e instanceof CourseError && [401, 403].includes(e.status)) {
        refresh();
        return;
      }
      setNotice(
        e instanceof CourseError && e.status === 409
          ? panelText("Версия устарела. Обновите страницу для загрузки сохранённых файлов.")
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
    <section className="calculator">
      <a href="#home" className="link">
        <ArrowLeft size={16} />
        {panelText("К карте курса")}
      </a>
      <div className="project-heading">
        <div>
          <div className="eyebrow">{panelText("Модуль 01 · Этап 06")}</div>
          <h1>{panelText("Проект «Калькулятор»")}</h1>
        </div>
        <div className="project-status" role="status">
          {panelText(messages[draft.status])}
          {draft.status === "offline" && (
            <button className="link" onClick={retry}>
              {panelText("Повторить")}
            </button>
          )}
        </div>
        <button
          className="primary"
          disabled={!available}
          onClick={() => {
            setTab("code");
            void start("submit");
          }}
        >
          {panelText("Сдать проект")}
        </button>
      </div>
      {!draft.local && (
        <p role="alert">
          {panelText("Хранилище вкладки недоступно. Дождитесь сохранения на сервере.")}
        </p>
      )}
      {remote && (
        <div className="conflict">
          <strong>{panelText("Выберите, какие файлы сохранить")}</strong>
          {(["calc", "parse"] as const).map((key) => (
            <details key={key}>
              <summary>
                {panelText("На сервере ·")} {names[key]}
              </summary>
              <pre>{remote[key]}</pre>
            </details>
          ))}
          <button className="link" disabled={tooLarge(draft.source)} onClick={() => resolve(true)}>
            {panelText("Сохранить оба моих файла")}
          </button>
          <button
            className="link"
            onClick={() => {
              resolve(false);
              setOutput("");
              setNotice("");
            }}
          >
            {panelText("Взять оба файла с сервера")}
          </button>
        </div>
      )}
      <div className="project-tabs">
        {[
          ["brief", panelText("Задание")],
          ["code", panelText("Код")],
          ["tests", panelText("Проверки")],
        ].map(([key, title]) => (
          <button key={key} aria-pressed={tab === key} onClick={() => setTab(key)}>
            {title}
          </button>
        ))}
      </div>
      <div className="project-layout" data-tab={tab}>
        <section className="project-brief">
          <h2>{panelText("Техническое задание")}</h2>
          <p>
            {panelText(
              "Напишите консольный калькулятор. В каждой строке по одному выражению, например",
            )}{" "}
            <code>7 / 2</code>
            {panelText(". Результат —")} <code>3.5</code>.
          </p>
          <ol>
            <li>
              {panelText("В")} <code>Parse</code>{" "}
              {panelText("разделите строку на число, знак и число. Используйте")}{" "}
              <code>strings.Fields</code> {panelText("и")} <code>strconv.ParseFloat</code>{" "}
              {panelText("с точностью 64 бита.")}
            </li>
            <li>
              {panelText("В")} <code>Calculate</code> {panelText("реализуйте операции")}{" "}
              <code>+ - * /</code>
              {panelText(". При успехе верните результат и")} <code>nil</code>.
            </li>
            <li>
              {panelText(
                "Верните ошибку при неверном вводе, неизвестном знаке или делении на ноль. Файл",
              )}{" "}
              <code>main.go</code> {panelText("напечатает")} <code>ERROR</code>.
            </li>
          </ol>
          <p>
            {panelText(
              "В режиме запуска проверьте свои примеры. Для зачёта сдайте оба файла вместе.",
            )}
          </p>
          <details className="project-guide">
            <summary>{panelText("Как разобрать строку")}</summary>
            <p>
              {panelText("Добавьте импорты")} <code>"strings"</code> {panelText("и")}{" "}
              <code>"strconv"</code> {panelText("в файл разбора.")}
            </p>
            <pre>parts := strings.Fields(line)</pre>
            <p>
              {panelText("Проверьте, что")} <code>len(parts) == 3</code>
              {panelText(", до обращения к элементам. Знак находится в")} <code>parts[1]</code>.
            </p>
            <pre>n, err := strconv.ParseFloat(parts[0], 64)</pre>
            <p>
              {panelText("Если")} <code>err != nil</code>
              {panelText(", верните ошибку. Повторите преобразование для второго числа из")}{" "}
              <code>parts[2]</code>.
            </p>
          </details>
        </section>
        <div className="project-code">
          <div className="file-strip" aria-label={panelText("Файлы проекта")}>
            {(Object.keys(names) as FileName[]).map((key) => (
              <button key={key} aria-pressed={key === active} onClick={() => select(key)}>
                {key === "main" || key === "mod" ? (
                  <LockKeyhole size={13} />
                ) : (
                  <FileCode2 size={14} />
                )}
                {names[key]}
              </button>
            ))}
          </div>
          <div className="screen">
            <div className="toolbar">
              {names[active]}
              {readonly && panelText(" · Только чтение")}
            </div>
            {files && snapshot ? (
              <Suspense fallback={<p>{panelText("Загружаем редактор…")}</p>}>
                <GoEditor
                  key={active}
                  ref={editor}
                  source={readonly ? snapshot[active] : files[active]}
                  locked={busy || readonly}
                  onEdit={(value) => {
                    if (readonly) return;
                    edit(JSON.stringify({ ...files, [active]: value }));
                    setNotice("");
                    setOutput("");
                  }}
                />
              </Suspense>
            ) : (
              <p>
                {draft.status === "loading"
                  ? panelText("Загружаем файлы…")
                  : panelText("Не удалось открыть файлы. Проверьте подключение.")}
              </p>
            )}
            <div className="project-stdin">
              <label htmlFor="stdin">{panelText("Ввод программы")}</label>
              <textarea
                id="stdin"
                rows={2}
                spellCheck={false}
                value={input}
                disabled={busy}
                onChange={(event) => setInput(event.target.value)}
              />
            </div>
            <div className="play-output" role="status">
              <strong>{panelText("Консоль")}</strong>
              <span>{notice || panelText("Здесь появится результат")}</span>
              {output && <pre>{output}</pre>}
              {diagnostic && (
                <button
                  onClick={() => {
                    select(diagnostic[1] === "calc" ? "calc" : "parse");
                    requestAnimationFrame(() => editor.current?.jump(Number(diagnostic[2])));
                  }}
                >
                  {panelText("К строке")} {diagnostic[2]} {panelText("в")} {diagnostic[1]}.go
                </button>
              )}
            </div>
          </div>
          <div className="project-toolbar">
            {busy ? (
              <button onClick={stop}>
                <Square size={15} />
                {panelText("Остановить")}
              </button>
            ) : (
              <button
                className="primary"
                disabled={!available || inputTooLong}
                onClick={() => start("run")}
              >
                <Play size={16} />
                {panelText("Запустить")}
              </button>
            )}
            {inputTooLong && <span>{panelText("Ввод превышает 4 КиБ")}</span>}
            <button className="link mobile-tests" onClick={() => setTab("tests")}>
              {panelText("Проверки ·")} {count}/{checks.length}
            </button>
          </div>
        </div>
        <aside className="project-tests">
          <h2>{panelText("Проверки")}</h2>
          {snapshot?.passed && (
            <strong>
              <Check size={18} />
              {panelText("Проект зачтён")}
            </strong>
          )}
          <progress
            aria-label={panelText("Проверки проекта")}
            max={checks.length || 1}
            value={count}
          />
          <p>
            {count} {panelText("из")} {checks.length} {panelText("для текущей версии")}
          </p>
          {checks.map((check) => (
            <div key={check.title}>
              {synced && check.passed ? (
                <Check size={17} aria-label={panelText("Пройдено")} />
              ) : (
                <Circle size={15} aria-label={panelText("Не зачтено")} />
              )}
              {panelText(check.title)}
            </div>
          ))}
          <p>
            {panelText(
              "Все пункты должны пройти за одну сдачу. Правки сохраняют полученный зачёт.",
            )}
          </p>
        </aside>
      </div>
    </section>
  );
}
