import { readingLocale } from "../i18n/ReadingLanguage";
import type { Locale } from "../routes";
import { named } from "../course";
import {
  CourseError,
  request,
  type RunResult,
  type TestReport,
  type CourseStage,
} from "./progress";

export type Task = {
  testCount?: number;
  kind: string;
  starter: string;
  feedback: string;
  id: string;
  title: string;
  requirement?: string;
  prompt: string;
  expected: string;
  control: boolean;
  solved: boolean;
  independent: boolean;
  revealed: boolean;
  variant: number;
};
export type Assessment = {
  locale?: Locale;
  passed: boolean;
  legacy: boolean;
  solved: number;
  required: number;
  independent: number;
  controlPassed: boolean;
  tasks: Task[];
};
export type Action =
  | { kind: "submit"; source: string }
  | { kind: "help"; level: number }
  | { kind: "retry" };
export type Reply = { assessment: Assessment; text?: string; result?: RunResult };

export function ready(stage: CourseStage) {
  return (
    (stage.status === "available" || stage.status === "completed") &&
    stage.lessons.length > 0 &&
    stage.lessons.every((l) => l.completed)
  );
}
export function pendingStage(stages: CourseStage[]) {
  return stages.find((stage) => stage.status === "available" && ready(stage));
}
function record(v: unknown): v is Record<string, unknown> {
  return !!v && typeof v === "object";
}
function count(v: unknown): v is number {
  return typeof v === "number" && Number.isSafeInteger(v) && v >= 0;
}
function isReport(
  value: unknown,
  total: number | undefined,
  correct: boolean,
): value is TestReport {
  if (!record(value) || !total || value.total !== total || !Array.isArray(value.passed))
    return false;
  const { passed, hint } = value;
  return (
    passed.length > 0 &&
    passed.length <= total &&
    passed.every((x) => typeof x === "boolean") &&
    (hint === undefined || typeof hint === "string") &&
    correct === (passed.length === total && passed.every(Boolean))
  );
}
function task(v: unknown): v is Task {
  return (
    record(v) &&
    (v.testCount === undefined || (count(v.testCount) && v.testCount > 1 && v.testCount <= 32)) &&
    (v.requirement === undefined || typeof v.requirement === "string") &&
    typeof v.prompt === "string" &&
    ["kind", "starter", "feedback"].every((k) => typeof v[k] === "string" && v[k].length > 0) &&
    typeof v.expected === "string" &&
    count(v.variant) &&
    v.variant > 0 &&
    ["control", "solved", "independent", "revealed"].every((k) => typeof v[k] === "boolean") &&
    named(v) &&
    /^[a-z][a-z0-9-]*$/.test(v.id)
  );
}
function valid(v: unknown): v is Assessment {
  return (
    record(v) &&
    typeof v.passed === "boolean" &&
    typeof v.legacy === "boolean" &&
    typeof v.controlPassed === "boolean" &&
    count(v.solved) &&
    count(v.independent) &&
    count(v.required) &&
    Array.isArray(v.tasks) &&
    v.tasks.length > 0 &&
    v.tasks.every(task) &&
    v.tasks.filter((t) => t.control).length === 1 &&
    new Set(v.tasks.map((t) => t.id)).size === v.tasks.length
  );
}
function path(stage: string) {
  if (!/^[a-z][a-z0-9-]*$/.test(stage)) throw new CourseError(404);
  return "stages/" + stage + "/assessment";
}
export async function fetchAssessment(stage: string, signal: AbortSignal) {
  const locale = readingLocale();
  const data: unknown = await (await request(path(stage), signal, undefined, locale)).json();
  if (!valid(data)) throw new CourseError(502);
  return { ...data, locale };
}
export async function attempt(
  stage: string,
  email: string,
  item: Task,
  action: Action,
  signal: AbortSignal,
): Promise<Reply> {
  const locale = readingLocale();
  const { kind, ...payload } = action;
  const data: unknown = await (
    await request(
      path(stage) + "/" + kind,
      signal,
      {
        email,
        taskId: item.id,
        variant: item.variant,
        ...payload,
      },
      locale,
    )
  ).json();
  if (
    !record(data) ||
    !valid(data.assessment) ||
    !data.assessment.tasks.some((t) => t.id === item.id)
  )
    throw new CourseError(502);
  const { text, status, output, correct } = data;
  const assessment = { ...data.assessment, locale };
  if (kind === "retry") return { assessment };
  if (kind === "help" && typeof text === "string") return { assessment, text };
  if (kind === "submit" && typeof output === "string") {
    if (status === "ok" && typeof correct === "boolean") {
      const result: RunResult = { status, correct, output, input: "", expected: item.expected };
      if (item.testCount || data.checks !== undefined) {
        if (!isReport(data.checks, item.testCount, correct)) throw new CourseError(502);
        result.checks = data.checks;
      }
      return { assessment, result };
    }
    if (
      status === "timeout" ||
      status === "compile_error" ||
      status === "runtime_error" ||
      status === "output_limit"
    )
      return { assessment, result: { status, output } };
  }
  throw new CourseError(502);
}
