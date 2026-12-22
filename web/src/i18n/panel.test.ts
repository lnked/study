import { readFileSync } from "node:fs";
import { expect, it } from "vitest";
import { locales } from "../routes";
import { panelText } from "./panel";
import lessons from "./lessons.json";
import panels from "./panel.json";
import assessment from "./assessment.json";

it("keeps every translation in the shared locale order", () => {
  const others = locales.filter((locale) => locale !== "ru");
  expect(Object.keys(panels).filter((key) => Object.hasOwn(assessment, key))).toEqual([]);
  expect(
    Object.keys(lessons).filter((k) => Object.hasOwn(panels, k) || Object.hasOwn(assessment, k)),
  ).toEqual([]);
  for (const [source, translations] of Object.entries({ ...panels, ...assessment, ...lessons })) {
    expect(panelText(source, "ru")).toBe(source);
    expect(translations, source).toHaveLength(others.length);
    others.forEach((locale, index) => {
      const value = panelText(source, locale);
      expect(value, source).toBe(translations[index]);
      expect(value.trim(), source).not.toBe("");
      expect(value, source).not.toMatch(/[▁�]|<unk>/u);
      // The example program prints the literal «Дом» in every locale.
      expect(source.includes("Дом") ? value.replaceAll("Дом", "") : value, source).not.toMatch(
        /[а-яё]/iu,
      );
    });
  }
});
it("covers every diagram caption and every literal panel label", () => {
  const sources = Object.values(
    import.meta.glob("../**/*.tsx", { query: "?raw", import: "default", eager: true }),
  ) as string[];
  const diagram = readFileSync("../api/internal/course/diagrams.go", "utf8");
  const matches = [
    ...diagram.matchAll(/"([^"\n]*[а-яё][^"\n]*)"/giu),
    ...sources.flatMap((source) => [...source.matchAll(/panelText\(\s*"([^"]+)"/gu)]),
  ];
  expect(matches.length).toBeGreaterThan(300);
  for (const [, key] of matches) expect(panelText(key, "en"), key).not.toBe(key);
});
