import { useHydrated } from "./Example";
import { useReadingLocale } from "./i18n/ReadingLanguage";
import { Student } from "./student/Student";
import { useEffect, useLayoutEffect, useState } from "react";
import { fetchCourse, type CourseState } from "./course";
import { Learning } from "./learning/Learning";
import { Login } from "./Login";
import { useSession } from "./useSession";
import { LoginPending, PublicPage } from "./PublicPage";
import { pagePath, legacyPath, localeOf, navigationURL } from "./routes";

export function App() {
  const [studyLocale] = useReadingLocale();
  const [state, setState] = useState<CourseState>({ status: "loading" });
  const [attempt, retry] = useState(0);
  const [route, setRoute] = useState(() => window.location.hash);
  const locale = localeOf(window.location.pathname);
  const path = pagePath(window.location.pathname);
  const lesson = path === "/lesson/";
  const hydrated = useHydrated();
  const privateRoute = path === "/" && locale === "ru" && !!route && route !== "#program";
  useLayoutEffect(() => {
    if (hydrated) document.documentElement.classList.remove("study-resuming");
  }, [hydrated]);
  const { account, checking, error: sessionError, refresh, update } = useSession(privateRoute);
  useEffect(() => {
    document.documentElement.lang =
      path === "/login/" || (account && !lesson && locale === "ru") || !import.meta.env.DEV
        ? studyLocale
        : locale;
  }, [studyLocale, account, path, lesson, locale]);
  useEffect(() => {
    function navigate() {
      const hash = window.location.hash;
      const redirect = legacyPath(hash);
      if (redirect) return window.location.replace(redirect);
      setRoute(hash);
      if (hash === "#program") return;
      requestAnimationFrame(() => {
        const target = document.getElementById("content");
        target?.focus({ preventScroll: true });
        window.scrollTo(0, 0);
      });
    }
    const redirect = legacyPath(window.location.hash);
    if (redirect) window.location.replace(redirect);
    window.addEventListener("hashchange", navigate);
    return () => window.removeEventListener("hashchange", navigate);
  }, []);
  useEffect(() => {
    const tag = document.querySelector<HTMLMetaElement>('meta[name="robots"]');
    if (!tag || !account || path !== "/") return;
    const initial = tag.content;
    tag.content = "noindex, nofollow";
    return () => {
      tag.content = initial;
    };
  }, [account, path]);
  useEffect(() => {
    const controller = new AbortController();
    fetchCourse(controller.signal)
      .then((course) => {
        if (!controller.signal.aborted) setState({ status: "ready", course });
      })
      .catch(() => {
        if (!controller.signal.aborted) setState({ status: "error" });
      });
    return () => controller.abort();
  }, [attempt]);
  if (path === "/login/") {
    if (account === undefined && !sessionError) return <LoginPending />;
    if (account === undefined)
      return (
        <main className="login" id="content" tabIndex={-1}>
          <p>Не удалось проверить вход.</p>
          <button className="link" onClick={refresh}>
            Повторить
          </button>
          <a href="/">К курсу</a>
        </main>
      );
    return (
      <Login
        key={account?.email ?? "guest"}
        account={account}
        onChange={(user) => {
          update(user);
          window.location.assign(user ? "/#resume" : navigationURL(studyLocale, false));
        }}
      />
    );
  }
  if (hydrated && privateRoute && account === undefined)
    return (
      <main className="wrap session-pending" id="content">
        {sessionError ? (
          <>
            <p role="alert">Не удалось проверить вход.</p>
            <button className="link" onClick={refresh}>
              Повторить
            </button>
          </>
        ) : (
          <p role="status">Проверяем вход…</p>
        )}
      </main>
    );
  if (account && !lesson && locale === "ru")
    return (
      <>
        {checking && (
          <p className="session-overlay" role="status">
            {sessionError ? "Нет связи. Урок откроется после проверки входа." : "Проверяем вход…"}
          </p>
        )}
        <div
          style={checking ? { visibility: "hidden" } : undefined}
          inert={checking}
          aria-hidden={checking}
        >
          <Student
            key={account.email + (route === "#settings" ? ":settings" : "")}
            email={account.email}
            route={route}
            refresh={refresh}
          >
            <Learning
              email={account.email}
              key={account.email + ":" + route}
              route={route}
              refresh={refresh}
            />
          </Student>
        </div>
      </>
    );
  return (
    <PublicPage
      locale={import.meta.env.DEV ? locale : studyLocale}
      preview={import.meta.env.DEV}
      lesson={lesson}
      state={state}
      signedIn={!!account}
      retry={() => {
        setState({ status: "loading" });
        retry((n) => n + 1);
      }}
    />
  );
}
