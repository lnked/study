import { panelText } from "../i18n/panel";
import { useEffect, useState } from "react";
import { work } from "../learning/work";
import { CourseError } from "../learning/progress";

type Status = { bot: string; linked: boolean; code?: string };
export function Telegram({ email }: { email: string }) {
  const [status, set] = useState<Status>();
  const [error, warn] = useState("");
  const [busy, lock] = useState(false);
  useEffect(() => {
    const c = new AbortController();
    work<Status>(email, "telegram", {}, c.signal)
      .then(set)
      .catch(() => {
        if (!c.signal.aborted) warn(panelText("Настройки Telegram недоступны."));
      });
    return () => c.abort();
  }, [email]);
  async function change(action: string) {
    lock(true);
    warn("");
    try {
      const next = await work<Status>(email, action);
      if (action === "telegram" && !next.linked && status?.code) {
        warn(panelText("Подтверждение пока не получено. Проверка выполняется раз в минуту."));
      } else set(next);
    } catch (e) {
      warn(
        e instanceof CourseError && e.status === 409
          ? panelText("Сохраните дни и время занятий. Если канал уже подключён, обновите статус.")
          : panelText("Не удалось обновить настройки Telegram."),
      );
    } finally {
      lock(false);
    }
  }
  return (
    <article>
      <h2>Telegram</h2>
      {status && (
        <>
          <p>
            {status.linked ? panelText("Чат подтверждён. ") : ""}
            {status.bot
              ? panelText(
                  "Для напоминаний используется расписание выше. Чтобы отписаться, нажмите «Отключить» или отправьте /stop боту.",
                )
              : panelText("На этом стенде бот не настроен. Сообщения не отправляются.")}
          </p>
          {status.code && (
            <>
              <p>
                {panelText("Откройте личный чат с @")}
                {status.bot}{" "}
                {panelText("и в течение 10 минут отправьте команду. Никому её не пересылайте.")}
              </p>
              <code>/start {status.code}</code>
            </>
          )}
          <div className="student-row">
            {status.bot && !status.linked && (
              <button disabled={busy} className="link" onClick={() => change("telegram-link")}>
                {status.code ? panelText("Новый код") : panelText("Подключить Telegram")}
              </button>
            )}
            {status.bot && (
              <button className="link" disabled={busy} onClick={() => change("telegram")}>
                {panelText("Обновить статус")}
              </button>
            )}
            {(status.linked || status.code) && (
              <button disabled={busy} className="link" onClick={() => change("telegram-unlink")}>
                {status.linked ? panelText("Отключить") : panelText("Отменить привязку")}
              </button>
            )}
          </div>
        </>
      )}
      <p role="status">{error}</p>
    </article>
  );
}
