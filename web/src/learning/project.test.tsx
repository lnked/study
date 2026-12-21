import { afterEach, expect, it, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { isProjectSource, projectRequest, unpack } from "./project";
import { CourseMap } from "./Map";
import { AssessmentPage } from "./AssessmentPage";
import { recovery, DraftSync } from "./drafts";
import type { CourseStage } from "./progress";

const starter = JSON.stringify({ calc: "package calc", parse: "package calc" });
const snapshot = {
  source: starter,
  starter,
  main: "main",
  mod: "module study",
  checks: [{ title: "Деление", passed: false }],
  version: 0,
  passed: false,
};
const email = "test@example.test";
const signal = new AbortController().signal;
afterEach(() => vi.unstubAllGlobals());

it("round-trips both files, including empty text, without accepting extra paths", () => {
  expect(unpack('{"parse":"","calc":"code"}')).toEqual({ calc: "code", parse: "" });
  for (const bad of [
    "null",
    "{",
    '{"parse":"a","calc":0}',
    '{"calc":"a","parse":"b","main":"override"}',
  ])
    expect(unpack(bad)).toBeUndefined();
});
it("runs a saved revision without submitting files, grades or answers", async () => {
  const api = vi
    .fn()
    .mockResolvedValueOnce(Response.json({ ...snapshot, status: "ok", output: "2" }));
  vi.stubGlobal("fetch", api);
  await projectRequest(email, { kind: "run", version: 0, input: "1 + 1" }, signal);
  const [path, opts] = api.mock.calls[0];
  expect(path).toBe("/api/v1/projects/calculator/run");
  expect(JSON.parse(opts.body)).toEqual({ email, input: "1 + 1", version: 0 });
});
it("rejects stale results and acknowledgements for another pair of files", async () => {
  vi.stubGlobal(
    "fetch",
    vi
      .fn()
      .mockResolvedValueOnce(Response.json({ ...snapshot, version: 1 }))
      .mockResolvedValueOnce(Response.json({ ...snapshot, version: 2, status: "ok", output: "" }))
      .mockResolvedValueOnce(new Response(null, { status: 409 })),
  );
  await expect(
    projectRequest(email, { kind: "save", version: 0, source: '{"calc":"","parse":""}' }, signal),
  ).rejects.toMatchObject({ status: 502 });
  await expect(projectRequest(email, { kind: "submit", version: 1 }, signal)).rejects.toMatchObject(
    { status: 502 },
  );
  await expect(projectRequest(email, { kind: "submit", version: 1 }, signal)).rejects.toMatchObject(
    { status: 409 },
  );
});
it("loads the server template at version zero without saving it", async () => {
  const notify = vi.fn();
  const write = vi.fn();
  const sync = new DraftSync(
    async () => snapshot,
    { read: () => undefined, write },
    notify,
    vi.fn(),
    "",
  );
  await sync.sync();
  expect(notify).toHaveBeenCalledWith(
    expect.objectContaining({ status: "ready", source: starter }),
  );
  expect(write).not.toHaveBeenCalled();
  sync.close();
});
it("links to an unlocked project without assuming a first lesson exists", () => {
  const stage: CourseStage = {
    id: "functions",
    title: "Функции",
    reason: "",
    status: "completed",
    lessons: [{ id: "double", title: "Возврат", completed: true }],
  };
  const project: CourseStage = {
    id: "calculator",
    project: true,
    title: "Калькулятор",
    reason: "",
    status: "available",
    lessons: [],
  };
  const map = (next: CourseStage) =>
    renderToStaticMarkup(
      <CourseMap
        progress={{
          lastLessonId: "double",
          modules: [{ id: "basics", title: "Темы", stages: [stage, next] }],
        }}
        busy={false}
        open={vi.fn()}
      />,
    );
  expect(map(project)).toContain("#project/calculator");
  expect(map({ ...project, status: "locked" })).not.toContain("#project/calculator");
  const page = renderToStaticMarkup(
    <AssessmentPage
      initial={{
        passed: true,
        legacy: false,
        solved: 8,
        required: 8,
        independent: 7,
        controlPassed: true,
        tasks: [],
      }}
      stage={stage}
      next={project}
      open={vi.fn()}
      refresh={vi.fn()}
      busy={false}
      email={email}
    />,
  );
  expect(page).toContain("#project/calculator");
});
it("ignores malformed project recovery data before any write, while preserving lesson text", async () => {
  const stored = { source: "{", version: 1 };
  vi.stubGlobal("sessionStorage", { getItem: () => JSON.stringify(stored), removeItem: vi.fn() });
  expect(recovery(email, "lesson").read()).toEqual(stored);
  const read = vi.fn().mockResolvedValue({ ...snapshot, version: 1 });
  const notify = vi.fn();
  const writer = new DraftSync(
    read,
    recovery(email, "project/calculator", isProjectSource),
    notify,
    vi.fn(),
    "",
  );
  await writer.sync();
  expect(notify).toHaveBeenLastCalledWith(
    expect.objectContaining({ status: "saved", source: starter }),
  );
  expect(read).toHaveBeenCalledOnce();
  writer.close();
});
