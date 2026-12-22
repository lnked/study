import { HeaderTools } from "../HeaderTools";
import { panelText } from "../i18n/panel";
import { Telegram } from "./Telegram";
import { useReadingLocale } from "../i18n/ReadingLanguage";
import { ui, lessonTitle } from "../i18n/study";
import { Insights, Privacy } from "./Insights";
import { Studio } from "./Studio";
import { createContext, useContext, useEffect, useRef, useState, type ReactNode } from "react";
import { CourseError, fetchProgress, type Progress } from "../learning/progress";
import { type Profile, type Save, student } from "./model";
import { Dashboard, Preferences } from "./Dashboard";
import { History } from "./History";
import { Library, Mark } from "./Library";
import "./student.css";
const Context = createContext<{ profile: Profile; save: Save } | null>(null);
export function LessonMark({ lessonId, step }: { lessonId: string; step: number }) {
  const state = useContext(Context);
  return state ? <Mark {...state} place={{ lessonId, step }} /> : null;
}
export function Student({
  email,
  route,
  refresh,
  children,
}: {
  email: string;
  route: string;
  refresh: () => void;
  children: ReactNode;
}) {
  const [profile, set] = useState<Profile>();
  const [progress, map] = useState<Progress>();
  const [error, fail] = useState("");
  const [attempt, retry] = useState(0);
  const pending = useRef<AbortController | null>(null);
  const [locale, choose] = useReadingLocale();
  const t = ui(locale);
  const routes = {
    "#progress": t.progress,
    "#projects": t.projects,
    "#history": t.history,
    "#library": t.library,
    "#settings": t.settings,
    "#studio": panelText("Редактор курса"),
  };
  const inProfile = Object.hasOwn(routes, route);
  const active = inProfile ? routes[route as keyof typeof routes] : undefined;
  useEffect(() => {
    const c = new AbortController();
    Promise.all([
      student<Profile>(email, "read", {}, c.signal),
      inProfile ? fetchProgress(c.signal) : undefined,
    ])
      .then(([data, course]) => {
        if (!c.signal.aborted) {
          set(data);
          map(course);
        }
      })
      .catch((e) => {
        if (c.signal.aborted) return;
        if (e instanceof CourseError && e.status === 401) refresh();
        else fail(panelText("Не удалось загрузить личные данные."));
      });
    return () => {
      c.abort();
      pending.current?.abort();
      pending.current = null;
    };
  }, [email, refresh, attempt, inProfile, route]);
  const save: Save = async (action, body) => {
    if (pending.current) return false;
    const c = new AbortController();
    pending.current = c;
    fail("");
    try {
      const result = await student<Profile>(email, action, body, c.signal);
      if (c.signal.aborted) return false;
      set(result);
      return true;
    } catch (e) {
      if (!c.signal.aborted) {
        if (e instanceof CourseError && e.status === 401) refresh();
        else if (e instanceof CourseError && e.status === 409 && action === "settings") {
          fail(panelText("Настройки изменились в другой вкладке. Проверьте обновлённые значения."));
          set(undefined);
          retry((n) => n + 1);
        } else
          fail(panelText("Не удалось сохранить изменения. Обновите данные и повторите попытку."));
      }
      return false;
    } finally {
      if (pending.current === c) pending.current = null;
    }
  };
  const stages = progress?.modules.flatMap((m) => m.stages) ?? [];
  const titles = new Map(
    stages.flatMap((s) => [s, ...s.lessons]).map((l) => [l.id, lessonTitle(locale, l)]),
  );
  const title = (id: string) => titles.get(id) ?? id;
  return (
    <>
      <header>
        <nav className="wrap student-nav">
          <a className="brand" href="#home">
            study<span>.</span>
          </a>
          <div className="student-links">
            <a href="#home">{t.home}</a>
            {Object.entries(routes)
              .filter(([hash]) => hash !== "#studio")
              .map(([hash, name]) => (
                <a key={hash} href={hash} aria-current={route === hash ? "page" : undefined}>
                  {name}
                </a>
              ))}
          </div>
          <HeaderTools locale={locale} choose={choose} account={t.account} />
        </nav>
      </header>
      {error && (
        <div className="wrap student-row" role="alert">
          {error}
          <button
            onClick={() => {
              fail("");
              retry((n) => n + 1);
            }}
          >
            {panelText("Обновить данные")}
          </button>
        </div>
      )}
      {active ? (
        <main className="wrap student" id="content" tabIndex={-1}>
          <div className="eyebrow">{locale === "ru" ? panelText("Личный кабинет") : t.profile}</div>
          <h1>
            {locale !== "ru"
              ? active
              : route === "#progress"
                ? panelText("Ваш прогресс в Go")
                : route === "#history"
                  ? panelText("История попыток")
                  : active}
          </h1>
          {profile && progress ? (
            route === "#studio" ? (
              <Studio email={email} />
            ) : route === "#progress" || route === "#projects" ? (
              <>
                <Insights
                  key={route}
                  email={email}
                  profile={profile}
                  stages={stages}
                  projects={route === "#projects"}
                />
                {route === "#progress" && (
                  <Dashboard profile={profile} save={save} stages={stages} />
                )}
              </>
            ) : route === "#library" ? (
              <Library profile={profile} save={save} title={title} />
            ) : route === "#history" ? (
              <History email={email} title={title} />
            ) : (
              <>
                <Preferences initial={profile.settings} email={email} save={save} />
                <Telegram email={email} />
                <Privacy email={email} />
              </>
            )
          ) : (
            !error && <p>{t.loading}</p>
          )}
        </main>
      ) : (
        <Context.Provider value={profile ? { profile, save } : null}>{children}</Context.Provider>
      )}
    </>
  );
}
