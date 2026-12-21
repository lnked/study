import { readingLocale } from "../i18n/ReadingLanguage";
import { topic } from "../i18n";
import { panelText } from "../i18n/panel";
import { useState } from "react";
import { week, type Profile, type Save, type Settings } from "./model";
import type { CourseStage } from "../learning/progress";
export function Dashboard({
  profile,
  save,
  stages,
}: {
  profile: Profile;
  save: Save;
  stages: CourseStage[];
}) {
  const days = week(profile.activity, profile.settings.timezone);
  const max = Math.max(1, ...days.map((d) => d.count));
  return (
    <div className="student-grid">
      <div>
        <article>
          <h2>{panelText("Активность за неделю")}</h2>
          <div className="week">
            {days.map((d) => (
              <div key={d.date}>
                <strong>{d.count}</strong>
                <i style={{ height: 4 + (92 * d.count) / max }} />
                <small>
                  {d.date.slice(8)}.{d.date.slice(5, 7)}
                </small>
              </div>
            ))}
          </div>
          <small>{profile.settings.timezone}</small>
        </article>
        <article>
          <h2>
            {panelText("Освоенные навыки ·")} {profile.skills.length}
          </h2>
          {profile.skills.length === 0 && (
            <p>{panelText("Завершите первый этап, чтобы увидеть результат.")}</p>
          )}
          {profile.skills.map((s) => (
            <p key={s.stageId}>✓ {topic(readingLocale(), { id: s.stageId, title: s.title })}</p>
          ))}
        </article>
      </div>
      <article>
        <h2>{panelText("Повторение")}</h2>
        <p>
          {panelText(
            "Возвращайтесь к теме через 1, 3, 7 и 14 дней после зачёта. Повторение добровольное.",
          )}
        </p>
        {profile.reviews.map((r) => {
          const stage = stages.find((s) => s.id === r.stageId);
          return (
            <section key={r.stageId + r.interval}>
              <a href={stage?.project ? "#project/calculator" : "#read/" + stage?.lessons[0]?.id}>
                {topic(readingLocale(), { id: r.stageId, title: r.title })}
              </a>
              <small>
                {r.date.split("-").reverse().join(".")} {panelText("· День")} {r.interval}
              </small>
              {r.due && (
                <button
                  className="link"
                  onClick={() => save("review", { stageId: r.stageId, interval: r.interval })}
                >
                  {panelText("Отметить повторение")}
                </button>
              )}
            </section>
          );
        })}
      </article>
    </div>
  );
}
export function Preferences({
  initial,
  save,
  email,
}: {
  initial: Settings;
  save: Save;
  email: string;
}) {
  const [busy, block] = useState(false);
  const [form, set] = useState(initial);
  const [saved, done] = useState(false);
  function patch(change: Partial<Settings>) {
    set({ ...form, ...change });
    done(false);
  }
  const zones = new Set([
    "UTC",
    initial.timezone,
    Intl.DateTimeFormat().resolvedOptions().timeZone,
    ...Intl.supportedValuesOf("timeZone"),
  ]);
  return (
    <form
      onSubmit={async (e) => {
        e.preventDefault();
        block(true);
        const ok = await save("settings", form);
        if (ok) set({ ...form, revision: form.revision + 1 });
        done(ok);
        block(false);
      }}
    >
      <fieldset disabled={busy}>
        <div className="student-grid">
          <article>
            <h2>{panelText("Напоминания")}</h2>
            <label className="student-row">
              <input
                type="checkbox"
                checked={form.emailEnabled}
                onChange={(e) => patch({ emailEnabled: e.target.checked })}
              />
              {panelText("Письма на")} {email}
            </label>
            <p>{panelText("На локальном стенде письма приходят в Mailpit.")}</p>
            <div className="student-row days">
              {[
                panelText("Пн"),
                panelText("Вт"),
                panelText("Ср"),
                panelText("Чт"),
                panelText("Пт"),
                panelText("Сб"),
                panelText("Вс"),
              ].map((day, i) => {
                const n = i + 1,
                  active = form.weekdays.includes(n);
                return (
                  <button
                    type="button"
                    aria-pressed={active}
                    key={day}
                    onClick={() =>
                      patch({
                        weekdays: active
                          ? form.weekdays.filter((x) => x !== n)
                          : [...form.weekdays, n].sort(),
                      })
                    }
                  >
                    {day}
                  </button>
                );
              })}
            </div>
            <label>
              {panelText("Время")}
              <input
                required
                type="time"
                value={form.time}
                onChange={(e) => patch({ time: e.target.value })}
              />
            </label>
            <label>
              {panelText("Часовой пояс")}
              <select value={form.timezone} onChange={(e) => patch({ timezone: e.target.value })}>
                {[...zones].map((z) => (
                  <option key={z}>{z}</option>
                ))}
              </select>
            </label>
          </article>
          <article>
            <h2>{panelText("Оформление")}</h2>
            {(["system", "light", "dark"] as const).map((v, i) => (
              <label className="student-row" key={v}>
                <input
                  name="theme"
                  type="radio"
                  checked={form.theme === v}
                  onChange={() => patch({ theme: v })}
                />
                {[panelText("Как в системе"), panelText("Светлая"), panelText("Тёмная")][i]}
              </label>
            ))}
          </article>
        </div>
        {form.emailEnabled && !form.weekdays.length && (
          <p>{panelText("Выберите хотя бы один день.")}</p>
        )}
        <button className="primary" disabled={form.emailEnabled && !form.weekdays.length}>
          {panelText("Сохранить настройки")}
        </button>
      </fieldset>
      {saved && <p role="status">{panelText("Настройки сохранены")}</p>}
    </form>
  );
}
