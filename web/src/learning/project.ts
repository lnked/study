import { CourseError, request, type RunResult } from "./progress";
import { isDraft, tooLarge, type Draft } from "./drafts";

export type Files = { calc: string; parse: string };
export type Project = Draft & {
  main: string;
  mod: string;
  starter: string;
  passed: boolean;
  checks: { title: string; passed: boolean }[];
  status?: RunResult["status"];
  output?: string;
};
export function unpack(source: string): Files | undefined {
  try {
    const files: unknown = JSON.parse(source);
    if (
      files &&
      typeof files === "object" &&
      Object.keys(files).length === 2 &&
      "calc" in files &&
      "parse" in files &&
      typeof files.calc === "string" &&
      typeof files.parse === "string"
    )
      return { calc: files.calc, parse: files.parse };
  } catch {
    /* A corrupt recovery buffer is not source code. */
  }
}

export function isProjectSource(source: string) {
  return !!unpack(source);
}
type Action =
  | { kind: "read" }
  | ({ kind: "save" } & Draft)
  | { kind: "run"; input: string; version: number }
  | { kind: "submit"; version: number };
function valid(value: unknown): value is Project {
  if (!isDraft(value) || tooLarge(value.source) || !unpack(value.source)) return false;
  return (
    "main" in value &&
    typeof value.main === "string" &&
    "mod" in value &&
    typeof value.mod === "string" &&
    "starter" in value &&
    typeof value.starter === "string" &&
    !!unpack(value.starter) &&
    "passed" in value &&
    typeof value.passed === "boolean" &&
    "checks" in value &&
    Array.isArray(value.checks) &&
    value.checks.length > 0 &&
    value.checks.every((c) => c && typeof c.title === "string" && typeof c.passed === "boolean")
  );
}
export async function projectRequest(email: string, action: Action, signal: AbortSignal) {
  const { kind, ...body } = action;
  const response = await request("projects/calculator/" + kind, signal, { email, ...body });
  const data: unknown = await response.json();
  if (!valid(data)) throw new CourseError(502);
  if (
    action.kind === "save" &&
    (data.source !== action.source || data.version !== action.version + 1)
  )
    throw new CourseError(502);
  if (
    (action.kind === "submit" || action.kind === "run") &&
    (data.version !== action.version ||
      !data.status ||
      !["ok", "compile_error", "runtime_error", "timeout", "output_limit"].includes(data.status) ||
      typeof data.output !== "string")
  )
    throw new CourseError(502);
  return data;
}
