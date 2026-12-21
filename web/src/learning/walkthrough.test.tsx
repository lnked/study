import { LessonGuide } from "./guide/Guide";
import { describeFrame, playback } from "./guide/model";
import { renderToStaticMarkup } from "react-dom/server";
import { it, expect, vi } from "vitest";
import { Trace } from "./Trace";
import { describeStep, isWalkthrough } from "./walkthrough";

const step = {
  line: 2,
  variables: [{ name: "sum", value: "3" }],
  output: "3\n",
  explanation: "Прибавляем 2.",
};
const data = {
  code: 'sum := 1\nsum += 2\nfmt.Println("<script>")',
  steps: [step],
  mistake: "Проверьте границы",
  exercise: { question: "Сколько?", choices: ["2", "3"] },
};
it("describes the highlighted line, state and output without relying on color", () => {
  expect(isWalkthrough(data)).toBe(true);
  expect(describeStep(step)).toContain("Строка 2. Прибавляем 2. Переменные: sum = 3. Вывод: 3");
  const html = renderToStaticMarkup(<Trace lessonId="test" data={data} />);
  expect(html).toContain('aria-current="step"><span aria-hidden="true">2</span>');
  expect(html).toContain("hljs-number");
  expect(html).toContain("&lt;script&gt;");
  expect(html).not.toContain("<script>");
  expect(html.match(/aria-disabled="true"/g)).toHaveLength(2);
});
it("guards line bounds, blank lines, missing explanations and invalid state", () => {
  for (const patch of [
    { line: 0 },
    { line: 4 },
    { line: 1.5 },
    { explanation: " " },
    { variables: [null] },
    { variables: [{ name: "v", value: 1 }] },
    { output: null },
  ]) {
    expect(isWalkthrough({ ...data, steps: [{ ...step, ...patch }] })).toBe(false);
  }
  expect(isWalkthrough({ ...data, code: "a\n \nb" })).toBe(false);
  expect(isWalkthrough({ ...data, steps: [] })).toBe(false);
  expect(isWalkthrough({ ...data, exercise: { question: "?", choices: ["1"] } })).toBe(false);
});

it("restores a step only for the current login and lesson", () => {
  const saved = { marker: "first", lessonId: "sum", index: 1 };
  const trace = { ...data, steps: [step, step] };
  function render(marker: string | null, id: string) {
    vi.stubGlobal("window", {
      localStorage: { getItem: () => marker },
      history: { state: { studyTrace: saved } },
    });
    return renderToStaticMarkup(<Trace lessonId={id} data={trace} />);
  }
  try {
    expect(render("first", "sum")).toContain("Шаг 2 из 2");
    expect(render("second", "sum")).toContain("Шаг 1 из 2");
    expect(render("first", "other")).toContain("Шаг 1 из 2");
    expect(render(null, "sum")).toContain("Шаг 1 из 2");
  } finally {
    vi.unstubAllGlobals();
  }
});

const diagramFrame = {
  line: 1,
  caption: "Две ячейки",
  rows: [{ label: "Массив", cells: ["1", "2"] }],
};
const guide = {
  id: "arrays-lab",
  sections: [
    { id: "first", title: "Копия", text: "Скопируйте массив." },
    { id: "second", title: "Запись", text: "Измените копию." },
  ],
  example: "a := [2]int{1,2}\nb := a\nb[0] = 3",
  question: "Изменится ли a?",
  choices: ["Да", "Нет"],
  explanation: "Хранение раздельное.",
  summary: "Это разные массивы.",
  diagram: {
    id: "copy",
    title: "Копирование",
    frames: [diagramFrame, { ...diagramFrame, line: 2 }, { ...diagramFrame, line: 3 }],
  },
};

it("accepts optional guides and rejects malformed diagrams before rendering", () => {
  expect(isWalkthrough({ ...data, guide })).toBe(true);
  expect(isWalkthrough({ ...data, guide: { ...guide, diagram: undefined } })).toBe(true);
  for (const patch of [
    { sections: [] },
    { choices: ["A", "A"] },
    { summary: "" },
    { diagram: { ...guide.diagram, frames: [] } },
    ...[{ line: 0 }, { line: 4 }, { rows: [{ label: "a", cells: [] }] }, { caption: "" }].map(
      (change) => ({
        diagram: {
          ...guide.diagram,
          frames: [diagramFrame, diagramFrame, { ...diagramFrame, ...change }],
        },
      }),
    ),
  ]) {
    expect(isWalkthrough({ ...data, guide: { ...guide, ...patch } })).toBe(false);
  }
});
it("renders an accessible, initially paused diagram and keeps the explanation behind a choice", () => {
  const html = renderToStaticMarkup(<LessonGuide guide={guide} />);
  for (const label of [
    "Копирование",
    "Скорость",
    "Воспроизвести",
    "Сбросить схему",
    "Выбрать кадр",
    "Кадр 1 из 3",
    describeFrame(diagramFrame),
    guide.summary,
  ])
    expect(html).toContain(label);
  expect(html).not.toContain(guide.explanation);
  expect(html).toContain('aria-current="step"');
});
it("stops playback on manual jumps and at the end, and ignores stale ticks", () => {
  const initial = { index: 0, playing: false };
  const playing = playback(initial, "toggle", 2);
  expect(playback(playing, "tick", 2)).toEqual({ index: 1, playing: true });
  const stopped = playback({ index: 1, playing: true }, "tick", 2);
  expect(stopped).toEqual({ index: 2, playing: false });
  expect(playback(stopped, "toggle", 2)).toEqual(playing);
  expect(playback(playing, "pause", 2)).toEqual(initial);
  expect(playback(playing, 1, 2)).toEqual({ index: 1, playing: false });
  expect(playback(stopped, 0, 2)).toEqual(initial);
  expect(playback(initial, "tick", 2)).toEqual(initial);
  expect(playback(playing, -1, 2)).toEqual(initial);
  expect(playback(initial, 3, 2)).toEqual(stopped);
});
