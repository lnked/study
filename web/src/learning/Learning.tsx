import { panelText } from "../i18n/panel";
import { Supplement } from "../student/Studio";
import { Workshop } from "./Workshop";
import { Calculator } from "./Calculator";
import { AssessmentPage } from "./AssessmentPage";
import { fetchAssessment, type Assessment } from "./assessment";
import { useEffect, useRef, useState } from "react";
import { CourseMap } from "./Map";
import { Reader } from "./Reader";
import {
  CourseError,
  fetchProgress,
  overview,
  readLesson,
  recordLesson,
  type Lesson,
  type Progress,
} from "./progress";
import "./learning.css";

type Screen = { progress: Progress; lesson?: Lesson; assessment?: Assessment };

export function Learning({
  email,
  route,
  refresh,
}: {
  email: string;
  route: string;
  refresh: () => void;
}) {
  const [, stageId, taskId] = route.split("/");
  const [screen, setScreen] = useState<Screen>();
  const [error, setError] = useState("");
  const [attempt, retry] = useState(0);
  const [busy, setBusy] = useState(false);
  const action = useRef<AbortController | null>(null);
  useEffect(() => {
    return () => action.current?.abort();
  }, []);
  useEffect(() => {
    const controller = new AbortController();
    const { signal } = controller;
    async function load() {
      const progress = await fetchProgress(signal);
      if (signal.aborted) return;
      if (route === "#resume") {
        window.location.replace(overview(progress).resume);
        return;
      }
      if (
        route === "#project/calculator" &&
        !progress.modules
          .flatMap((m) => m.stages)
          .some(
            (s) =>
              s.id === "calculator" &&
              s.project &&
              (s.status === "available" || s.status === "completed"),
          )
      ) {
        setError(panelText("Проект недоступен."));
        return;
      }
      const assessment = route.startsWith("#stage/")
        ? await fetchAssessment(stageId, signal)
        : undefined;
      let lesson: Lesson | undefined;
      if (route.startsWith("#read/")) {
        if (progress.lastLessonId !== stageId) {
          await recordLesson(stageId, "open", signal, email);
          progress.lastLessonId = stageId;
        }
        lesson = await readLesson(stageId, signal);
      }
      if (!signal.aborted) setScreen({ progress, lesson, assessment });
    }
    load().catch((e) => {
      if (signal.aborted) return;
      if (e instanceof CourseError && e.status === 401) refresh();
      else setError(e instanceof CourseError ? e.message : panelText("Не удалось загрузить курс."));
    });
    return () => controller.abort();
  }, [attempt, route, refresh, stageId, email]);
  async function change(id: string, kind: "open" | "complete") {
    if (action.current) return;
    const controller = new AbortController();
    action.current = controller;
    const { signal } = controller;
    setBusy(true);
    setError("");
    try {
      await recordLesson(id, kind, signal, email);
      if (signal.aborted) return;
      if (kind === "open") window.location.hash = "#read/" + id;
      else {
        const progress = await fetchProgress(signal);
        if (!signal.aborted)
          setScreen((previous) =>
            previous?.lesson
              ? { progress, lesson: { ...previous.lesson, completed: true } }
              : previous,
          );
      }
    } catch (e) {
      if (signal.aborted) return;
      if (e instanceof CourseError && e.status === 401) refresh();
      else
        setError(
          e instanceof CourseError
            ? e.message
            : panelText("Не удалось сохранить прогресс. Повторите попытку."),
        );
    } finally {
      if (!signal.aborted) {
        action.current = null;
        setBusy(false);
      }
    }
  }
  const open = (id: string) => void change(id, "open");
  const lesson = screen?.lesson;
  const stages = screen?.progress.modules.flatMap((m) => m.stages) ?? [];
  const stage = stages.find((s) => s.id === stageId);

  return (
    <main
      className={"wrap learning " + (lesson ? "reading" : "course-map")}
      tabIndex={-1}
      id="content"
    >
      {error && (
        <div role="alert" className="course-error">
          {error}
          {!screen && (
            <>
              <button
                className="link"
                onClick={() => {
                  setError("");
                  retry((n) => n + 1);
                }}
              >
                {panelText("Повторить")}
              </button>
              <a href="#home">{panelText("К карте курса")}</a>
            </>
          )}
        </div>
      )}
      {!screen && !error && <p role="status">{panelText("Загружаем курс…")}</p>}
      {screen &&
        (route.startsWith("#workshop/") ? (
          <Workshop stage={stageId} email={email} />
        ) : route === "#project/calculator" ? (
          <Calculator email={email} refresh={refresh} />
        ) : screen.assessment && stage ? (
          <AssessmentPage
            initial={screen.assessment}
            stage={stage}
            next={stages[stages.indexOf(stage) + 1]}
            {...{ taskId, refresh, email, open, busy }}
          />
        ) : lesson ? (
          <>
            <Reader
              email={email}
              refresh={refresh}
              lesson={lesson}
              progress={screen.progress}
              busy={busy}
              complete={() => change(lesson.id, "complete")}
              open={open}
            />
            <Supplement email={email} lesson={lesson.id} />
          </>
        ) : (
          <CourseMap progress={screen.progress} busy={busy} open={open} />
        ))}
    </main>
  );
}
