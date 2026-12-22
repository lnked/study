import { afterEach, expect, it, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { AssessmentPage } from "./AssessmentPage";
import {
  attempt,
  fetchAssessment,
  pendingStage,
  ready,
  type Task,
  type Assessment,
} from "./assessment";
import type { CourseStage } from "./progress";

const stage: CourseStage = {
  id: "intro",
  title: "Ввод",
  status: "available",
  reason: "",
  lessons: [{ id: "first", title: "Старт", completed: true }],
};
const item: Task = {
  kind: "Контрольная",
  starter: "package main",
  feedback: "Сравните ответ",
  id: "final",
  title: "Финал",
  prompt: "Выведите x",
  expected: "x\n",
  variant: 2,
  control: true,
  solved: false,
  revealed: false,
  independent: false,
};
const report: Assessment = {
  passed: false,
  legacy: false,
  solved: 0,
  independent: 0,
  required: 8,
  controlPassed: false,
  tasks: [item],
};
afterEach(() => vi.unstubAllGlobals());

it("resumes an available assessment only after the lessons", () => {
  expect(ready({ ...stage, lessons: [] })).toBe(false);
  expect(ready({ ...stage, lessons: [{ ...stage.lessons[0], completed: false }] })).toBe(false);
  expect(
    pendingStage([{ ...stage, status: "completed" }, { ...stage, status: "locked" }, stage]),
  ).toBe(stage);
});
it("renders server credit and preserves pre-migration results", () => {
  const view = (initial: Assessment) =>
    renderToStaticMarkup(
      <AssessmentPage
        initial={initial}
        stage={stage}
        next={stage}
        refresh={() => {}}
        open={() => {}}
        email="a"
        busy={false}
      />,
    );
  expect(view(report)).toContain("Условия зачёта");
  expect(view(report)).not.toContain("Следующий этап");
  expect(view({ ...report, legacy: true, passed: true })).toContain("Зачёт сохранён");
  expect(view({ ...report, passed: true })).toContain("Следующий этап");
});
it("binds attempts to a variant without sending expected output or client verdicts", async () => {
  const api = vi
    .fn()
    .mockResolvedValueOnce(
      Response.json({ assessment: report, status: "ok", correct: false, output: "y" }),
    );
  vi.stubGlobal("fetch", api);
  const response = await attempt(
    "intro",
    "a",
    item,
    { kind: "submit", source: "src" },
    new AbortController().signal,
  );
  expect(api.mock.calls[0][0]).toBe("/api/v1/stages/intro/assessment/submit");
  expect(JSON.parse(api.mock.calls[0][1].body)).toEqual({
    email: "a",
    source: "src",
    taskId: "final",
    variant: 2,
  });
  expect(response.result).toMatchObject({ expected: "x\n", correct: false, output: "y" });
});
it("propagates stale variants and rejects ambiguous task lists", async () => {
  const api = vi
    .fn()
    .mockResolvedValueOnce(new Response(null, { status: 409 }))
    .mockResolvedValueOnce(Response.json({ ...report, tasks: [item, item] }));
  vi.stubGlobal("fetch", api);
  const signal = new AbortController().signal;
  await expect(
    attempt("intro", "a", item, { kind: "help", level: 4 }, signal),
  ).rejects.toMatchObject({ status: 409 });
  await expect(fetchAssessment("intro", signal)).rejects.toMatchObject({ status: 502 });
  await expect(fetchAssessment("../intro", signal)).rejects.toMatchObject({ status: 404 });
});

it("distinguishes preserved credit from a reveal on the current variant", () => {
  const retry = { ...item, id: "ticket", control: false, solved: true, revealed: false };
  const html = renderToStaticMarkup(
    <AssessmentPage
      initial={{ ...report, tasks: [retry, item] }}
      stage={stage}
      refresh={() => {}}
      open={() => {}}
      email="a"
      busy={false}
    />,
  );
  expect(html).toContain("Балл сохранён · Можно решить самостоятельно");
  expect(html).not.toContain("Зачтено с решением");
});

it("accepts a failed private case without receiving its argument or output", async () => {
  const test = { ...item, testCount: 3 };
  const checks = { total: 3, passed: [true, false, true], hint: "Проверьте границы" };
  const reply = {
    assessment: { ...report, tasks: [test] },
    status: "ok",
    correct: false,
    output: item.expected,
    checks,
  };
  vi.stubGlobal(
    "fetch",
    vi
      .fn()
      .mockResolvedValueOnce(Response.json(reply))
      .mockResolvedValueOnce(Response.json({ ...reply, correct: true }))
      .mockResolvedValueOnce(Response.json({ ...reply, checks: undefined })),
  );
  const send = () =>
    attempt(
      "loops",
      "a",
      test,
      { kind: "submit", source: "package main" },
      new AbortController().signal,
    );
  expect((await send()).result?.checks).toEqual(checks);
  await expect(send()).rejects.toMatchObject({ status: 502 });
  await expect(send()).rejects.toMatchObject({ status: 502 });
});

it("explains the return type used by the task template", () => {
  const view = (id: string) =>
    renderToStaticMarkup(
      <AssessmentPage
        initial={{ ...report, tasks: [{ ...item, testCount: 6 }] }}
        stage={{ ...stage, id }}
        taskId="final"
        refresh={() => {}}
        open={() => {}}
        email="a"
        busy={false}
      />,
    );
  expect(view("conditions")).toContain("возвращает строку");
  expect(view("conditions")).not.toContain("return n + 17");
  expect(view("loops")).toContain("return n + 17");
});

it("sends the chosen locale for assessment reads and actions", async () => {
  vi.stubGlobal("localStorage", { getItem: () => "fr" });
  const api = vi
    .fn()
    .mockResolvedValueOnce(Response.json(report))
    .mockResolvedValueOnce(Response.json({ assessment: report, text: "Indice" }));
  vi.stubGlobal("fetch", api);
  const signal = new AbortController().signal;
  await fetchAssessment("intro", signal);
  await attempt("intro", "a", item, { kind: "help", level: 1 }, signal);
  for (const [, init] of api.mock.calls) expect(init.headers["X-Study-Locale"]).toBe("fr");
});

it("keeps the language of in-flight reads and submissions when the header changes", async () => {
  let language = "ru";
  vi.stubGlobal("localStorage", { getItem: () => language });
  let release!: () => void;
  const gate = new Promise<void>((resolve) => {
    release = resolve;
  });
  vi.stubGlobal("fetch", async (_url: string, init: RequestInit) => {
    await gate;
    return Response.json(
      init.method === "POST"
        ? { assessment: report, status: "compile_error", output: "err" }
        : report,
    );
  });
  const signal = new AbortController().signal;
  const initial = fetchAssessment("intro", signal);
  const pending = attempt("intro", "a", item, { kind: "submit", source: "src" }, signal);
  language = "en";
  release();
  expect((await initial).locale).toBe("ru");
  expect((await pending).assessment.locale).toBe("ru");
  expect((await fetchAssessment("intro", signal)).locale).toBe("en");
});
