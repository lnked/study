import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it, vi, afterEach } from "vitest";
import { countLabel, parseCourse, fetchCourse, type Course } from "./course";
import { Syllabus } from "./Syllabus";
import { Example, GoSample } from "./Example";

const course: Course = {
  version: "1",
  modules: [
    {
      id: "basics",
      title: "Основы",
      stages: [
        { id: "types", title: "Типы" },
        { id: "intro", title: "Введение" },
      ],
    },
  ],
};

describe("public course", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });
  it("accepts a versioned outline", () => {
    expect(parseCourse(course)).toEqual(course);
  });
  it.each([
    null,
    {},
    { version: 1, modules: [] },
    { version: "1", modules: [null] },
    { version: "1", modules: [{ id: "a", title: "A", stages: [{}] }] },
  ])("rejects malformed responses %j", (value) => {
    expect(() => parseCourse(value)).toThrow();
  });
  it("fails on HTTP errors even with a valid body", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(Response.json(course, { status: 503 })));
    await expect(fetchCourse(new AbortController().signal)).rejects.toThrow("Курс недоступен");
  });
  it.each([
    [1, "этап"],
    [2, "этапа"],
    [11, "этапов"],
    [14, "этапов"],
    [21, "этап"],
    [35, "этапов"],
  ] as const)("formats %i", (n, word) => {
    expect(countLabel(n, ["этап", "этапа", "этапов"])).toBe(n + " " + word);
  });
});
describe("guest view", () => {
  it("exposes only the intro link, even when reordered", () => {
    const html = renderToStaticMarkup(
      <Syllabus state={{ status: "ready", course }} retry={() => {}} />,
    );
    expect(html).toContain('href="/lesson/">Введение');
    expect(html.match(/href=/g)).toHaveLength(1);
    expect(html).toContain("Типы");
    expect(html).toContain("с любого урока или проекта");
  });
  it("distinguishes loading, empty and failed states", () => {
    const view = (state: Parameters<typeof Syllabus>[0]["state"]) =>
      renderToStaticMarkup(<Syllabus state={state} retry={() => {}} />);
    expect(view({ status: "loading" })).toContain("Загружаем");
    expect(view({ status: "ready", course: { version: "1", modules: [] } })).toContain(
      "нет модулей",
    );
    expect(view({ status: "error" })).toContain("Повторить");
  });
  it("shows an editable string and labelled output", () => {
    const html = renderToStaticMarkup(<Example />);
    expect(html).toContain('aria-label="Текст сообщения"');
    expect(html).toContain("Привет, Go!");
    expect(html).toContain("<output>");
  });
});

it("escapes user text as one Go string literal", () => {
  const html = renderToStaticMarkup(<GoSample message={'a\\n"b'} />);
  expect(html).toContain(String.raw`&quot;a\\n\&quot;b&quot;`);
});
