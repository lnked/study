import { Login } from "../Login";
import { createHash } from "node:crypto";
import { renderToStaticMarkup } from "react-dom/server";
import { it, expect, vi } from "vitest";
import { locales } from "../routes";
import { ui, lessonTitle } from "./study";
import { localizedPractice } from "./practice";
import { LessonGuide } from "../learning/guide/Guide";
import { isGuide } from "../learning/guide/model";
import { sendCode } from "../auth";
import { request } from "../learning/progress";
import { glossary } from "./glossary";

it.each(locales)("has complete study copy for %s", (locale) => {
  const t = ui(locale);
  for (const value of Object.values(t)) {
    expect(value.trim()).not.toBe("");
    if (locale !== "ru") expect(value).not.toMatch(/[а-яё]/i);
  }
  for (const id of [
    "print-line",
    "print-order",
    "declare",
    "compare",
    "loop-sum",
    "double-value",
    "safe-division",
    "arrays-lab",
  ]) {
    const title = lessonTitle(locale, { id, title: "Исходник" });
    if (locale !== "ru") expect(title).not.toBe("Исходник");
  }
  const exercise = { question: "test", choices: ["Больше", "Не больше", "Обе строки"] };
  const updated = localizedPractice(locale, "compare", exercise);
  expect(updated.choices.slice(0, 2)).toEqual(exercise.choices.slice(0, 2));
  expect(updated.choices[2]).toBe(t.both);
});

it("uses the current guide translation without changing code, falling back only where absent", () => {
  const copy = {
    theory: "A value",
    practice: "Write it",
    question: "Which?",
    choices: ["One", "Two"],
    explanation: "Count once",
    summary: "One value",
  };
  const guide = {
    id: "test",
    sections: [
      { id: "first", title: "A", text: "Первый" },
      { id: "second", title: "B", text: "Второй" },
    ],
    example: 'fmt.Println("Старт")',
    question: "Сколько?",
    choices: ["1", "2"],
    explanation: "Один раз",
    summary: "Ответ",
    translations: { en: copy },
  };
  expect(isGuide(guide)).toBe(true);
  expect(isGuide({ ...guide, translations: { en: { ...copy, choices: ["1", "1"] } } })).toBe(false);
  const html = renderToStaticMarkup(<LessonGuide guide={guide} locale="en" />);
  for (const text of [copy.theory, copy.practice, copy.question, copy.summary, "Старт"])
    expect(html).toContain(text);
  expect(html).not.toContain("Первый");
  expect(renderToStaticMarkup(<LessonGuide guide={guide} locale="fr" />)).toContain('lang="ru"');
});

it("transmits the selected locale without changing authorization or OTP payloads", async () => {
  const fetch = vi.fn().mockResolvedValue(new Response(null, { status: 204 }));
  vi.stubGlobal("fetch", fetch);
  vi.stubGlobal("localStorage", { getItem: () => "es" });
  try {
    await sendCode("local@example.test", "fr");
    await request("lessons/declare/help", new AbortController().signal, {
      level: 1,
      email: "local@example.test",
    });
    expect(fetch.mock.calls[0][1].headers["X-Study-Locale"]).toBe("fr");
    expect(JSON.parse(fetch.mock.calls[0][1].body)).toEqual({ email: "local@example.test" });
    expect(fetch.mock.calls[1][1].headers["X-Study-Locale"]).toBe("es");
  } finally {
    vi.unstubAllGlobals();
  }
});

it("flags changes to source UI strings and glossary pending translation review", () => {
  expect(
    createHash("sha256")
      .update(JSON.stringify([ui("ru"), glossary("ru")]))
      .digest("hex"),
  ).toBe("b99abb89ef960558f6dc00ef49c3903f0b80100619134fd5379c455902691722");
});

it("returns a signed-in learner from login to the private course regardless of the public URL", () => {
  const html = renderToStaticMarkup(
    <Login account={{ email: "test@example.test" }} onChange={() => {}} />,
  );
  expect(html).toContain('class="primary" href="/#home"');
});
