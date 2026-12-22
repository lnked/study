import { afterEach, expect, it, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { CourseMap } from "./Map";
import {
  checkAnswer,
  fetchProgress,
  overview,
  readLesson,
  recordLesson,
  type Progress,
} from "./progress";

function sample(): Progress {
  return {
    lastLessonId: "",
    modules: [
      {
        id: "basics",
        title: "Основы",
        stages: [
          {
            id: "intro",
            title: "Введение",
            reason: "",
            status: "available",
            lessons: [
              { id: "one", title: "Первый", completed: false },
              { id: "two", title: "Второй", completed: false },
            ],
          },
          {
            id: "types",
            title: "Типы",
            reason: "Завершите введение",
            status: "locked",
            lessons: [],
          },
          {
            id: "loops",
            title: "Циклы",
            reason: "Ещё не опубликовано",
            status: "unpublished",
            lessons: [],
          },
        ],
      },
    ],
  };
}
afterEach(() => vi.unstubAllGlobals());

it("shows locked reasons and only published accessible actions", () => {
  const progress = sample();
  const html = renderToStaticMarkup(<CourseMap progress={progress} busy={false} open={() => {}} />);
  expect(html).toContain("Завершите введение");
  expect(html).toContain("Ещё не опубликовано");
  expect(html).toContain("Начать курс");
  expect(html.match(/class="lesson-link"/g)).toHaveLength(2);
  expect(overview(progress).suggested?.id).toBe("one");
});
it("prefers the last unfinished lesson, then the first unfinished lesson", () => {
  const progress = sample();
  progress.lastLessonId = "two";
  expect(overview(progress).suggested?.id).toBe("two");
  const stage = progress.modules[0].stages[0];
  stage.lessons[1].completed = true;
  expect(overview(progress).suggested?.id).toBe("one");
  stage.lessons[0].completed = true;
  stage.status = "completed";
  expect(overview(progress)).toMatchObject({ done: 1, total: 3, suggested: { id: "two" } });
});
it("resumes the chosen topic across gaps without advancing skipped stages", () => {
  const progress = sample();
  const stages = progress.modules[0].stages;
  const project = { ...stages[0], id: "calculator", project: true, lessons: [] };
  const advanced = {
    ...stages[0],
    id: "advanced",
    lessons: [
      { id: "later", title: "Тема", completed: false },
      { id: "last", title: "Итог", completed: false },
    ],
  };
  stages.push(project, advanced);
  expect(overview(progress)).toMatchObject({ resume: "#home", suggested: { id: "one" } });
  progress.lastLessonId = "later";
  stages[0].lessons.forEach((l) => (l.completed = true));
  expect(overview(progress)).toMatchObject({ resume: "#read/later", suggested: { id: "later" } });
  advanced.lessons[0].completed = true;
  expect(overview(progress).next?.id).toBe("last");
  advanced.lessons[1].completed = true;
  expect(overview(progress)).toMatchObject({ resume: "#stage/advanced", done: 0 });
  advanced.status = "completed";
  expect(overview(progress)).toMatchObject({ practice: { id: "intro" }, done: 1 });
  stages[0].status = "completed";
  progress.lastLessonId = "two";
  expect(overview(progress).resume).toBe("#project/calculator");
});
it("never offers hidden lessons or follows stale progress", () => {
  const progress = sample();
  progress.lastLessonId = "hidden";
  progress.modules[0].stages[1].lessons.push({ id: "hidden", title: "Скрытый", completed: false });
  expect(overview(progress).last).toBeUndefined();
});
it("records position only on explicit actions and reads through GET", async () => {
  const signal = new AbortController().signal;
  const api = vi
    .fn()
    .mockResolvedValueOnce(new Response("{}"))
    .mockResolvedValueOnce(
      Response.json({
        id: "one",
        title: "Первый",
        text: "Текст",
        completed: false,
        walkthrough: sampleTrace,
      }),
    )
    .mockResolvedValueOnce(new Response(null, { status: 204 }));
  vi.stubGlobal("fetch", api);
  await recordLesson("one", "open", signal, "test");
  await readLesson("one", signal);
  await recordLesson("one", "complete", signal, "test");
  expect(
    api.mock.calls.map(([url, options]) => [url, options.method ?? "GET", options.body]),
  ).toEqual([
    ["/api/v1/lessons/one/open", "POST", JSON.stringify({ email: "test" })],
    ["/api/v1/lessons/one", "GET", undefined],
    ["/api/v1/lessons/one/complete", "POST", JSON.stringify({ email: "test" })],
  ]);
});
it("rejects invalid paths, denied requests and invalid progress", async () => {
  const signal = new AbortController().signal;
  const api = vi
    .fn()
    .mockResolvedValueOnce(new Response(null, { status: 403 }))
    .mockResolvedValueOnce(Response.json({}));
  vi.stubGlobal("fetch", api);
  await expect(readLesson("../auth", signal)).rejects.toMatchObject({ status: 404 });
  await expect(readLesson("locked", signal)).rejects.toMatchObject({ status: 403 });
  await expect(fetchProgress(signal)).rejects.toMatchObject({ status: 502 });
  expect(api).toHaveBeenCalledTimes(2);
});
it("rejects malformed entries and accepts the corrected response on retry", async () => {
  const signal = new AbortController().signal;
  const invalid = sample();
  const stage = invalid.modules[0].stages[0];
  const api = vi.fn();
  for (const patch of [
    { lessons: [null] },
    { lessons: [{ id: "one", title: "Первый", completed: "false" }] },
    { status: "unknown" },
    { reason: {} },
    { title: null },
  ]) {
    invalid.modules[0].stages[0] = { ...stage, ...patch } as typeof stage;
    api.mockResolvedValueOnce(Response.json(invalid));
  }
  api.mockResolvedValueOnce(Response.json(sample()));
  vi.stubGlobal("fetch", api);
  for (let i = 0; i < 5; i++)
    await expect(fetchProgress(signal)).rejects.toMatchObject({ status: 502 });
  await expect(fetchProgress(signal)).resolves.toEqual(sample());
});

const sampleTrace = {
  code: "package main\nfunc main() {}",
  steps: [{ line: 2, explanation: "Вход в main", variables: [], output: "" }],
  mistake: "Не забудьте скобки.",
  exercise: { question: "Где начинается выполнение?", choices: ["main", "fmt"] },
};
it("rejects a broken walkthrough before rendering the reader", async () => {
  const sample = { id: "one", title: "Первый", text: "Текст", completed: false };
  const api = vi
    .fn()
    .mockResolvedValue(
      Response.json({ ...sample, walkthrough: { ...sampleTrace, steps: [null] } }),
    );
  vi.stubGlobal("fetch", api);
  await expect(readLesson("one", new AbortController().signal)).rejects.toMatchObject({
    status: 502,
  });
});
it("submits choice zero without completing the lesson and handles denials", async () => {
  const api = vi
    .fn()
    .mockResolvedValueOnce(Response.json({ correct: false, feedback: "Подумайте ещё" }))
    .mockResolvedValueOnce(new Response(null, { status: 403 }))
    .mockResolvedValueOnce(Response.json({ correct: 1 }));
  vi.stubGlobal("fetch", api);
  const signal = new AbortController().signal;
  await expect(checkAnswer("one", 0, signal)).resolves.toEqual({
    correct: false,
    feedback: "Подумайте ещё",
  });
  expect(api).toHaveBeenCalledTimes(1);
  expect(api).toHaveBeenCalledWith(
    "/api/v1/lessons/one/practice",
    expect.objectContaining({ method: "POST", body: '{"choice":0}' }),
  );
  await expect(checkAnswer("one", 0, signal)).rejects.toMatchObject({ status: 403 });
  await expect(checkAnswer("one", 0, signal)).rejects.toMatchObject({ status: 502 });
});
