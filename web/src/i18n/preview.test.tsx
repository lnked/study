import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import { renderToStaticMarkup } from "react-dom/server";
import { expect, test, vi } from "vitest";
import { publication } from "../../seo";
import { Syllabus } from "../Syllabus";
import { localeOf, locales, pagePath, pageURL, preferredLocale, rememberLocale } from "../routes";
import { copy, count, topic } from "./index";
import { ru } from "./ru";

const origin = "https://study.school";
const preview = publication(origin, "true", false, true);
const production = publication(origin, "true", true);
const template = readFileSync(new URL("../../index.html", import.meta.url), "utf8");

test("the translated topic list still matches the source catalog", () => {
  const catalog = readFileSync(
    new URL("../../../api/internal/course/catalog.go", import.meta.url),
    "utf8",
  );
  const entries = [...catalog.matchAll(/^\t{2,3}\{ID: "([^"]+)", Title: "([^"]+)"/gm)].map(
    ([, id, title]) => [id, title],
  );
  expect(entries).toHaveLength(42);
  expect(Object.fromEntries(entries)).toEqual(ru.topics);
  // Review the translated copy whenever the Russian source changes.
  expect(createHash("sha256").update(JSON.stringify(ru)).digest("hex")).toBe(
    "becd47e043b72c6afced2f31dd9ce87e3ce70adf04411bb6ae2ac5d59c3896a6",
  );
});

test.each(locales)("complete and consistent public copy for %s", (locale) => {
  const t = copy(locale);
  expect(Object.keys(t).sort()).toEqual(Object.keys(ru).sort());
  expect(Object.keys(t.topics).sort()).toEqual(Object.keys(ru.topics).sort());
  for (const value of [
    ...Object.values(t).filter((v) => typeof v === "string"),
    ...Object.values(t.topics),
  ]) {
    expect(value.trim()).not.toBe("");
    if (locale !== "ru") expect(value).not.toMatch(/[а-яё]/i);
  }
  expect(t.lessonIntro.match(/\{\w+\}/g)?.sort()).toEqual(["{main}", "{print}"]);
  expect(t.question.match(/\{\w+\}/g)).toEqual(["{call}"]);
  for (const lesson of [false, true]) {
    const path = pageURL(locale, lesson);
    const page = lesson ? "/lesson/" : "/";
    expect(localeOf(path)).toBe(locale);
    expect(pagePath(path)).toBe(page);
    const html = preview.render(template, page, locale);
    expect(html).toContain(`lang="${locale}"`);
    expect(html).toContain(`<h1>${lesson ? t.lessonTitle : t.title}</h1>`);
    expect(html).toContain("noindex, nofollow");
    expect(html).toContain(`rel="canonical" href="${origin}${path}"`);
    expect(html).toContain(`property="og:title" content="${lesson ? t.lessonMeta : t.courseMeta}"`);
    expect(html).toMatch(/hreflang="x-default"/i);
    expect(html).toContain("Привет, Go!");
    expect(html).toContain("fmt.Println");
    expect(html).toContain(`href="${pageURL(locale, !lesson)}"`);
    for (const other of locales)
      expect(html.toLowerCase()).toContain(`hreflang="${other.toLowerCase()}"`);
    if (locale !== "ru") {
      expect(html).toContain(t.notice);
      expect(html).toContain(`/og/${locale}-${lesson ? "lesson" : "course"}.png`);
      expect(production.sitemap).not.toContain(path);
      expect(() => production.render(template, page, locale)).toThrow("Unpublished");
    }
  }
  const modules = [
    { id: "basics", title: "Основы", stages: [{ id: "intro", title: "Знакомство с Go" }] },
  ];
  const syllabus = renderToStaticMarkup(
    <Syllabus
      locale={locale}
      state={{ status: "ready", course: { version: "test", modules } }}
      retry={() => {}}
    />,
  );
  expect(syllabus).toContain(t.topics.basics);
  expect(syllabus).toContain(t.topics.intro);
  expect(syllabus).toContain(`href="${pageURL(locale, true)}"`);
});

test("Russian links remain canonical, invalid locales do not create pages", () => {
  expect(production.render(template, "/")).not.toContain("/en/");
  for (const path of ["/en/login/", "/en/other/", "/unknown/", "/zh/lesson/"])
    expect(pagePath(path)).toBeUndefined();
  expect(count("ru", 21, "stage")).toBe("21 этап");
  expect(count("en", 1, "module")).toBe("1 module");
  expect(count("zh-CN", 35, "stage")).toBe("35个阶段");
  expect(topic("de", { id: "future", title: "Новый этап" })).toBe("Новый этап");
});

test("remember a valid choice and tolerate disabled storage", () => {
  let saved = "invalid";
  try {
    vi.stubGlobal("localStorage", {
      getItem: () => saved,
      setItem: (_: string, value: string) => {
        saved = value;
      },
    });
    expect(preferredLocale()).toBe("ru");
    rememberLocale("pt-BR");
    expect(preferredLocale()).toBe("pt-BR");
    vi.stubGlobal("localStorage", undefined);
    expect(preferredLocale()).toBe("ru");
    expect(() => rememberLocale("fr")).not.toThrow();
  } finally {
    vi.unstubAllGlobals();
  }
});
