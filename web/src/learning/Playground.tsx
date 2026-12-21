import { panelText } from "../i18n/panel";
import { useEffect, useRef, useState } from "react";
import { X, CodeXml } from "lucide-react";
import { CourseError, execute, type RunResult } from "./progress";
import "./playground.css";

import { Hints } from "./Hints";
import { useDraft } from "./useDraft";
import { tooLarge } from "./drafts";
import { CodePanel, EditorTabs, labels, failure } from "./CodePanel";
const saveStatus = {
  loading: "Загружаем черновик…",
  ready: "Пример из урока",
  saved: "Сохранено",
  pending: "Сохраняем…",
  offline: "Нет связи с сервером",
  conflict: "Конфликт версий",
  large: "Размер кода превышает 32 КиБ.",
};
export function Playground({
  email,
  title,
  expected,
  id,
  initial,
  refresh,
}: {
  email: string;
  title: string;
  expected: string;
  id: string;
  initial: string;
  refresh: () => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null);
  const pending = useRef<AbortController | null>(null);
  const [opened, setOpened] = useState(false);
  const [tab, setTab] = useState("code");

  const { draft, edit: save, resolve, retry } = useDraft(email, id, initial, refresh, opened);
  const { source, status } = draft;
  const [result, setResult] = useState<RunResult>();
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const tooLong = tooLarge(source);
  const disabled = status === "loading" || busy || !source.trim() || tooLong;
  useEffect(() => () => pending.current?.abort(), []);
  function edit(value: string) {
    save(value);
    setMessage("");
    setResult(undefined);
  }
  function stop() {
    if (!pending.current) return;
    pending.current.abort();
    pending.current = null;
    setBusy(false);
    setMessage(panelText("Запрос отменён."));
  }
  async function start(action: "run" | "check") {
    if (disabled || pending.current) return;
    const controller = new AbortController();
    pending.current = controller;
    setTab("console");
    setBusy(true);
    setResult(undefined);
    setMessage(
      action === "run" ? panelText("Запускаем программу…") : panelText("Проверяем вывод…"),
    );
    try {
      const reply = await execute(id, source, action, controller.signal, email);
      if (controller.signal.aborted) return;
      setResult(reply);
      setMessage(
        reply.correct === undefined
          ? labels[reply.status]
          : reply.correct
            ? panelText("Вывод совпадает с примером.")
            : panelText("Вывод отличается от примера. Проверьте пробелы и переносы строк."),
      );
    } catch (e) {
      if (controller.signal.aborted) return;
      if (e instanceof CourseError && e.status === 401) {
        dialog.current?.close();
        refresh();
      } else setMessage(failure(e));
    } finally {
      if (pending.current === controller) {
        pending.current = null;
        setBusy(false);
      }
    }
  }
  return (
    <>
      <button
        className="try-code"
        onClick={() => {
          setOpened(true);
          dialog.current?.showModal();
        }}
      >
        <CodeXml size={17} />
        {panelText("Изменить и запустить")}
      </button>
      <dialog className="playground" ref={dialog} onClose={stop} aria-labelledby="play-title">
        <div className="play-header">
          <h2 id="play-title">{title}</h2>
          <button
            aria-label={panelText("Закрыть редактор")}
            onClick={() => dialog.current?.close()}
          >
            <X size={21} />
          </button>
        </div>
        <EditorTabs tab={tab} setTab={setTab} />
        <div className="play-grid" data-tab={tab}>
          <div className="play-task">
            <div className="eyebrow">{panelText("Задание")}</div>
            <p>
              {panelText(
                "Напишите программу, которая выведет текст из примера. Сохраните пробелы и переносы строк.",
              )}
            </p>
            <h3>{panelText("Ожидаемый вывод")}</h3>
            <pre>{expected}</pre>
            <Hints id={id} email={email} refresh={refresh} />
          </div>
          <div className="play-work">
            <div className="draft-status" role="status">
              {panelText(saveStatus[status])}
              {status === "offline" && (
                <button className="link" onClick={retry}>
                  {panelText("Повторить")}
                </button>
              )}
            </div>
            {!draft.local && (
              <p role="alert">
                {panelText("Хранилище вкладки недоступно. Дождитесь сохранения на сервере.")}
              </p>
            )}
            {["offline", "conflict", "large"].includes(status) && (
              <p>{panelText("Пока код не сохранён на сервере, не закрывайте вкладку.")}</p>
            )}
            {draft.remote && (
              <div className="conflict">
                <strong>{panelText("На сервере другая версия")}</strong>
                <pre>{draft.remote.source || panelText("Пустой файл")}</pre>
                <button className="link" disabled={busy || tooLong} onClick={() => resolve(true)}>
                  {panelText("Сохранить мой код поверх неё")}
                </button>
                <button
                  className="link"
                  disabled={busy}
                  onClick={() => {
                    resolve(false);
                    setResult(undefined);
                    setMessage("");
                  }}
                >
                  {panelText("Взять версию сервера")}
                </button>
              </div>
            )}
            <CodePanel
              email={email}
              ready={opened && status !== "loading"}
              reset={panelText("Вернуть пример")}
              {...{ busy, source, initial, edit, result, message, setTab, disabled, start, stop }}
            />
          </div>
        </div>
      </dialog>
    </>
  );
}
