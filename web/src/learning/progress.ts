import { panelText } from "../i18n/panel";
import { readingLocale } from "../i18n/ReadingLanguage";
import { isWalkthrough, type Walkthrough } from "./walkthrough";
import { named, type Stage } from "../course";

export type LessonInfo = Stage & { completed: boolean };
export type Lesson = LessonInfo & { text: string; walkthrough: Walkthrough };
export type CourseStage = Stage & {
  project?: boolean;
  status: "locked" | "available" | "completed" | "unpublished";
  reason: string;
  lessons: LessonInfo[];
};
export type Progress = { lastLessonId: string; modules: (Stage & { stages: CourseStage[] })[] };

export function ready(stage: CourseStage) {
  return (
    (stage.status === "available" || stage.status === "completed") &&
    stage.lessons.length > 0 &&
    stage.lessons.every((l) => l.completed)
  );
}

export function overview(progress: Progress) {
  const stages = progress.modules.flatMap((m) => m.stages);
  const accessible = stages.filter((s) => s.status === "available" || s.status === "completed");
  const index = accessible.findIndex((s) => s.lessons.some((l) => l.id === progress.lastLessonId));
  const recent = accessible[index];
  const last = recent?.lessons.find((l) => l.id === progress.lastLessonId);
  // Stay in the chosen stage, then continue forward before revisiting skipped stages.
  const available = (s: CourseStage) => s.status === "available";
  const current =
    accessible.slice(Math.max(index, 0)).find(available) ?? accessible.find(available);
  const next = current?.lessons.find((l) => !l.completed);
  const project = current?.project ? current : undefined;
  const practice = current && ready(current) ? current : undefined;
  const suggested = last && !last.completed ? last : (next ?? last);
  const resume = !last
    ? "#home"
    : project
      ? "#project/calculator"
      : practice
        ? "#stage/" + practice.id
        : "#read/" + last.id;
  return {
    total: stages.length,
    done: stages.filter((s) => s.status === "completed").length,
    current,
    project,
    practice,
    resume,
    last,
    next,
    suggested,
  };
}

export class CourseError extends Error {
  constructor(
    readonly status: number,
    readonly response?: Response,
  ) {
    super(
      status === 401
        ? panelText("Сессия истекла. Войдите снова.")
        : status === 403
          ? panelText("Урок пока недоступен. Проверьте условия на карте курса.")
          : status === 404
            ? panelText("Урок не найден.")
            : panelText("Не удалось связаться с сервером. Попробуйте ещё раз."),
    );
  }
}
export async function request(
  path: string,
  signal: AbortSignal,
  body?: object,
  locale = readingLocale(),
) {
  const response = await fetch("/api/v1/" + path, {
    cache: "no-store",
    signal,
    headers: {
      ...(body && { "Content-Type": "application/json" }),
      ...((path.startsWith("lessons/") && path.endsWith("/help")) ||
      /^stages\/[^/]+\/assessment(?:\/|$)/.test(path)
        ? { "X-Study-Locale": locale }
        : {}),
    },
    ...(body && {
      method: "POST",
      body: JSON.stringify(body),
    }),
  });
  if (!response.ok) throw new CourseError(response.status, response);
  return response;
}

export function lessonPath(id: string) {
  if (!/^[a-z][a-z0-9-]*$/.test(id)) throw new CourseError(404);
  return "lessons/" + id;
}
function isLesson(value: unknown): value is LessonInfo {
  return named(value) && "completed" in value && typeof value.completed === "boolean";
}

function isStage(value: unknown): value is CourseStage {
  return (
    named(value) &&
    (!("project" in value) || typeof value.project === "boolean") &&
    "status" in value &&
    (value.status === "locked" ||
      value.status === "completed" ||
      value.status === "available" ||
      value.status === "unpublished") &&
    "reason" in value &&
    typeof value.reason === "string" &&
    "lessons" in value &&
    Array.isArray(value.lessons) &&
    value.lessons.every(isLesson)
  );
}

export async function fetchProgress(signal: AbortSignal): Promise<Progress> {
  const result: unknown = await (await request("progress", signal)).json();
  if (
    !result ||
    typeof result !== "object" ||
    !("lastLessonId" in result) ||
    typeof result.lastLessonId !== "string" ||
    !("modules" in result) ||
    !Array.isArray(result.modules) ||
    !result.modules.every(
      (unit: unknown) =>
        named(unit) && "stages" in unit && Array.isArray(unit.stages) && unit.stages.every(isStage),
    )
  )
    throw new CourseError(502);
  return { lastLessonId: result.lastLessonId, modules: result.modules };
}
export async function readLesson(id: string, signal: AbortSignal): Promise<Lesson> {
  const result: unknown = await (await request(lessonPath(id), signal)).json();
  if (
    !isLesson(result) ||
    result.id !== id ||
    !("text" in result) ||
    typeof result.text !== "string" ||
    !("walkthrough" in result) ||
    !isWalkthrough(result.walkthrough)
  )
    throw new CourseError(502);
  return { ...result, text: result.text, walkthrough: result.walkthrough };
}
export async function recordLesson(
  id: string,
  action: "open" | "complete",
  signal: AbortSignal,
  email: string,
) {
  await request(lessonPath(id) + "/" + action, signal, { email });
}

export type Evaluation = { correct: boolean; feedback: string };

export async function checkAnswer(
  id: string,
  choice: number,
  signal: AbortSignal,
): Promise<Evaluation> {
  const data: unknown = await (
    await request(lessonPath(id) + "/practice", signal, { choice })
  ).json();
  if (
    !data ||
    typeof data !== "object" ||
    !("correct" in data) ||
    typeof data.correct !== "boolean" ||
    !("feedback" in data) ||
    typeof data.feedback !== "string"
  )
    throw new CourseError(502);
  return { correct: data.correct, feedback: data.feedback };
}

export type TestReport = { total: number; passed: boolean[]; hint?: string };
export type RunResult = {
  checks?: TestReport;
  status: "ok" | "compile_error" | "runtime_error" | "timeout" | "output_limit";
  output: string;
  correct?: boolean;
  input?: string;
  expected?: string;
};
export async function execute(
  id: string,
  source: string,
  action: "run" | "check",
  signal: AbortSignal,
  email: string,
): Promise<RunResult> {
  const response = await request(
    lessonPath(id) + "/" + action,
    signal,
    action === "check" ? { source, email } : { source },
  );
  const data: unknown = await response.json();
  if (!data || typeof data !== "object" || !("status" in data)) throw new CourseError(502);
  const { status } = data;
  if (status === "ok" && action === "check") {
    if (!("correct" in data) || typeof data.correct !== "boolean") throw new CourseError(502);
    if (
      !("input" in data) ||
      typeof data.input !== "string" ||
      !("expected" in data) ||
      typeof data.expected !== "string" ||
      !("output" in data) ||
      typeof data.output !== "string"
    )
      throw new CourseError(502);
    return {
      status,
      output: data.output,
      input: data.input,
      expected: data.expected,
      correct: data.correct,
    };
  }
  if (
    (status === "ok" ||
      status === "compile_error" ||
      status === "runtime_error" ||
      status === "timeout" ||
      status === "output_limit") &&
    "output" in data &&
    typeof data.output === "string"
  )
    return { status, output: data.output };
  throw new CourseError(502);
}
