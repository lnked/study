import { useState } from "react";
import {
  ArrowLeft,
  ArrowRight,
  BookOpen,
  Braces,
  Calculator,
  Check,
  Layers,
  Lightbulb,
  Terminal,
} from "lucide-react";
import type { CourseState } from "./course";
import { copy, count } from "./i18n";
import { HeaderTools } from "./HeaderTools";
import { useReadingLocale } from "./i18n/ReadingLanguage";
import { navigationURL, rememberLocale, type Locale } from "./routes";
import { Syllabus } from "./Syllabus";
import { Example, useHydrated } from "./Example";

function Overview({ state, locale }: { state: CourseState; locale: Locale }) {
  const t = copy(locale);
  const features = [
    [Layers, t.steps, t.stepsText],
    [Terminal, t.practice, t.practiceText],
    [Lightbulb, t.hints, t.hintsText],
    [Braces, t.projects, t.projectsText],
  ] as const;
  const modules = state.status === "ready" ? state.course.modules : [];
  return (
    <>
      <div className="eyebrow">{t.beginner}</div>
      <h1>{t.title}</h1>
      <p className="intro">{t.intro}</p>
      <div className="actions">
        <a className="primary" href={navigationURL(locale, true)}>
          {t.start} <ArrowRight size={19} />
        </a>
        {modules.length === 0 ? (
          <span className="count-placeholder" aria-hidden="true" />
        ) : (
          <span>
            <BookOpen size={18} />
            {count(locale, modules.length, "module")} ·{" "}
            {count(
              locale,
              modules.reduce((n, m) => n + m.stages.length, 0),
              "stage",
            )}
          </span>
        )}
      </div>
      <Example locale={locale} />
      <section className="features">
        <h2>{t.features}</h2>
        <div>
          {features.map(([Icon, title, body]) => (
            <article key={title}>
              <Icon size={22} />
              <h3>{title}</h3>
              <p>{body}</p>
            </article>
          ))}
        </div>
      </section>
    </>
  );
}

const code = { "{main}": "main", "{print}": "fmt.Println", "{call}": 'fmt.Println("Привет, Go!")' };
function withCode(text: string) {
  return text
    .split(/(\{(?:main|print|call)\})/)
    .map((piece) =>
      Object.hasOwn(code, piece) ? (
        <code key={piece}>{code[piece as keyof typeof code]}</code>
      ) : (
        piece
      ),
    );
}
function Lesson({ locale }: { locale: Locale }) {
  const t = copy(locale);

  const hydrated = useHydrated();
  const [choice, choose] = useState("");
  const answer = "Привет, Go!";
  return (
    <>
      <a id="lesson" className="link" href={navigationURL(locale, false)}>
        <ArrowLeft size={17} />
        {t.back}
      </a>
      <div className="eyebrow">{t.lessonTag}</div>
      <h1>{t.lessonTitle}</h1>
      <p className="intro">{withCode(t.lessonIntro)}</p>
      <Example locale={locale} />
      <section className="quiz">
        <h2>{t.quiz}</h2>
        <p>{withCode(t.question)}</p>
        {['"Привет, Go!"', answer, "fmt.Println"].map((option) => (
          <button
            disabled={!hydrated}
            key={option}
            aria-pressed={choice === option}
            onClick={() => choose(option)}
          >
            {option}
          </button>
        ))}
        <p role="status">{choice && (choice === answer ? t.correct : t.wrong)}</p>
      </section>
    </>
  );
}

function Project({ locale }: { locale: Locale }) {
  const t = copy(locale);
  return (
    <section className="project">
      <div className="eyebrow">
        <Calculator size={19} />
        {t.project}
      </div>
      <h2>{t.calculator}</h2>
      <p>{t.projectText}</p>
      <ul>
        <li>
          <Check size={17} />
          {t.arithmetic}
        </li>
        <li>
          <Check size={17} />
          {t.zero}
        </li>
      </ul>
    </section>
  );
}

export function LoginPending() {
  return (
    <main className="login" id="content" tabIndex={-1}>
      <h1>Вход в study</h1>
      <p className="requires-js" role="status">
        Проверяем вход…
      </p>
      <noscript>Для входа нужен JavaScript.</noscript>
      <a href="/">К курсу</a>
    </main>
  );
}

export function PublicPage({
  locale = "ru",
  preview = false,
  lesson,
  state,
  signedIn,
  retry,
}: {
  locale?: Locale;
  preview?: boolean;
  lesson: boolean;
  state: CourseState;
  signedIn: boolean;
  retry: () => void;
}) {
  const t = copy(locale);
  const [, choose] = useReadingLocale();
  function rememberLanguage() {
    if (preview) rememberLocale(locale);
  }
  return (
    <>
      <header>
        <nav className="wrap">
          <a className="brand" href={navigationURL(locale, false)}>
            study<span>.</span>
          </a>
          <a href="#program">{t.program}</a>
          <HeaderTools
            locale={locale}
            choose={(next) => {
              choose(next);
              if (preview)
                window.location.assign(navigationURL(next, lesson) + window.location.hash);
            }}
            account={signedIn ? t.account : undefined}
            onAccount={rememberLanguage}
          />
          {!signedIn && (
            <a href="/login/" onClick={rememberLanguage}>
              {t.login}
            </a>
          )}
          <a href={navigationURL(locale, !lesson)} className="primary">
            {lesson ? t.overview : t.trial}
          </a>
        </nav>
        {locale !== "ru" && <p className="wrap preview-note">{t.notice}</p>}
      </header>
      <main className="wrap" id="content" tabIndex={-1}>
        <div>
          {lesson ? <Lesson locale={locale} /> : <Overview locale={locale} state={state} />}
        </div>
        <aside>
          <Project locale={locale} />
          <Syllabus locale={locale} state={state} retry={retry} />
        </aside>
      </main>
    </>
  );
}
