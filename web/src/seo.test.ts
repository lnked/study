import { readFileSync } from "node:fs";
import { expect, test } from "vitest";
import { publication } from "../seo";
import { legacyPath, pagePath, pages, type Page } from "./routes";

const origin = "https://learn.study.ru";
const site = publication(origin, "true", true);

function template(page: Page) {
  return readFileSync(new URL(".." + page + "index.html", import.meta.url), "utf8");
}

test("all entry points render distinct text, canonical and social cards before JS", () => {
  const titles = new Set<string>();
  const descriptions = new Set<string>();
  const headings = new Set<string>();
  for (const page of pages) {
    expect(pagePath(page)).toBe(page);
    expect(pagePath(page + "index.html")).toBe(page);
    const html = site.render(template(page), page);
    const cover = { "/": "course", "/lesson/": "lesson", "/login/": "default" }[page];
    expect(html).toContain('rel="stylesheet" href="/src/styles.css"');
    expect(html).toContain("<noscript>");
    expect(html).toContain('class="requires-js"');
    expect(html.match(/<h1>/g)).toHaveLength(1);
    headings.add(html.match(/<h1>([^<]+)<\/h1>/)![1]);
    titles.add(html.match(/<title>([^<]+)<\/title>/)![1]);
    descriptions.add(html.match(/name="description" content="([^"]+)"/)![1]);
    expect(html).toContain(`rel="canonical" href="${origin}${page}"`);
    for (const property of [
      "title",
      "description",
      "url",
      "site_name",
      "type",
      "locale",
      "image",
      "image:alt",
    ]) {
      expect(html).toContain(`property="og:${property}"`);
    }
    expect(html).toContain(`property="og:url" content="${origin}${page}"`);
    expect(html).toContain(`property="og:image" content="${origin}/og/${cover}.png"`);
    expect(html).toContain('name="twitter:card" content="summary_large_image"');
    expect(html).toContain(page === "/login/" ? "noindex, nofollow" : "index, follow");
    if (page !== "/login/") {
      expect(html).toContain("fmt.Println");
      expect(html).toContain('href="/login/"');
      expect(html).toContain(page === "/" ? 'href="/lesson/"' : 'href="/"');
    }
  }
  for (const group of [headings, titles, descriptions]) expect(group.size).toBe(3);
});

test("only catalog and sample lesson appear in the enabled sitemap", () => {
  expect(site.robots).toContain("Sitemap: " + origin + "/sitemap.xml");
  expect(site.sitemap.match(/<loc>.*?<\/loc>/g)).toEqual([
    `<loc>${origin}/</loc>`,
    `<loc>${origin}/lesson/</loc>`,
  ]);
  expect(pagePath("/missing/")).toBeUndefined();
  expect(legacyPath("#lesson")).toBe("/lesson/");
  expect(legacyPath("#login")).toBe("/login/");
  expect(legacyPath("#read/print-line")).toBeUndefined();
});

test("development and unconfigured production are never indexed", () => {
  for (const blocked of [
    publication(origin, "true", false),
    publication(origin, undefined, true),
    publication(undefined, "true", true),
    publication("https://study.example", "true", true),
  ]) {
    expect(blocked.robots).toContain("Disallow: /\n");
    expect(blocked.sitemap).not.toContain("<loc>");
    expect(blocked.render(template("/"), "/")).toContain("noindex, nofollow");
  }
  for (const invalid of [
    "http://study.ru",
    origin + "/path",
    origin + "?test",
    origin + "#x",
    "https://user@study.ru",
    'https://evil.ru">',
  ]) {
    expect(() => publication(invalid, "true", true)).toThrow();
  }
});

test("the header, sample and quiz are disabled before hydration", () => {
  for (const page of ["/", "/lesson/"] as const) {
    const html = site.render(template(page), page);
    const controls = html.match(/<(?:input|button|select)\b[^>]*>/g) ?? [];
    expect(controls).toHaveLength(page === "/" ? 5 : 8);
    for (const control of controls) expect(control).toContain('disabled=""');
  }
});
