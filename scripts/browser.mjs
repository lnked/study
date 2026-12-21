import { chromium } from "playwright-core";
import { createServer } from "../web/node_modules/vite/dist/node/index.js";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
const { api, token, ids, runner } = JSON.parse(readFileSync(0, "utf8"));
assert.equal(new URL(api).hostname, "127.0.0.1");
const root = "http://127.0.0.1:5291/";
const vite = await createServer({
  root: resolve("web"),
  logLevel: "error",
  server: { host: "127.0.0.1", port: 5291, strictPort: true, hmr: false, proxy: { "/api": api } },
});
let browser;
try {
  await vite.listen();
  browser = await chromium.launch(
    process.env.CHROME_PATH ? { executablePath: process.env.CHROME_PATH } : { channel: "chrome" },
  );
  const ctx = await browser.newContext();
  await ctx.addCookies([
    { url: root, name: "study-dev", value: token, httpOnly: true, sameSite: "Strict" },
  ]);
  const p = await ctx.newPage();
  const errors = [];
  p.on("pageerror", (e) => errors.push(e.message));
  p.setDefaultTimeout(12000);
  await p.goto(root + "#home");
  await p.locator(".map-title").waitFor();
  assert.equal(ids.length, 36);
  let diagramId;
  for (const width of [1440, 375]) {
    await p.setViewportSize({ width, height: 900 });
    let diagrams = 0;
    for (const id of ids) {
      await p.goto(root + "#read/" + id);
      await p.locator('.lesson-guide[data-guide="' + id + '"]').waitFor();
      const buttons = p.locator(".guide-question button");
      assert.equal(await buttons.count(), 2, id);
      await buttons.first().click();
      assert((await p.locator(".guide-question [role=status]").innerText()).trim(), id);
      const slider = p.locator(".diagram-range input");
      if (await slider.count()) {
        diagramId ??= id;
        diagrams++;
        await slider.press("End");
        assert.equal(await slider.inputValue(), await slider.getAttribute("max"));
        await slider.press("Home");
        assert.equal(await slider.inputValue(), "1");
      }
      assert(
        await p.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1),
        id + " horizontal overflow " + width,
      );
    }
    console.log(width, ids.length, "lessons", diagrams, "diagrams");
    assert.equal(diagrams, 13);
  }
  for (const locale of ["en", "es", "pt-BR", "de", "fr", "zh-CN", "ru"]) {
    await p.evaluate((language) => localStorage.setItem("study:public-language", language), locale);
    await p.goto(root + "#read/" + diagramId);
    await p.reload();
    await p.locator('.lesson-guide[lang="' + locale + '"] .diagram-state p').waitFor();
    assert.equal(await p.locator("html").getAttribute("lang"), locale);
    if (locale !== "ru")
      assert.doesNotMatch(await p.locator(".diagram-state p").innerText(), /[а-яё]/iu);
    for (const route of ["read/" + diagramId, "projects", "settings", "progress", "home"]) {
      await p.goto(root + "#" + route);
      await p
        .locator(
          route === "home"
            ? ".map-title"
            : route.startsWith("read")
              ? ".diagram-state"
              : "main.student h1",
        )
        .waitFor();
      assert(
        await p.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1),
        locale + " overflow " + route,
      );
    }
    console.log("mobile", locale);
  }
  await p.goto(root + "#studio");
  await p.getByText("Добавить задачу", { exact: true }).click();
  const task = p.locator(".studio-tasks details").first();
  await task.locator("summary").click();
  const program =
    'package main\nimport "fmt"\nfunc main(){ var n int; fmt.Scan(&n); fmt.Println(n*2) }';
  for (const [i, text] of ["Удвоение", "Удвойте число", program, program, "4", "8"].entries())
    await task.locator("textarea").nth(i).fill(text);
  await p.getByText("Сохранить черновик", { exact: true }).click();
  await p.getByText("Черновик сохранён", { exact: true }).waitFor();
  if (runner) {
    await p.getByText("Опубликовать", { exact: true }).click();
    await p.getByText("Опубликовано", { exact: true }).waitFor({ timeout: 80000 });
    await p.goto(root + "#read/" + ids[0]);
    await p.locator(".extra-task .cm-content").waitFor();
    await p.locator(".extra-task button.primary").click();
    await p.getByText("Готово · 1 из 1", { exact: true }).waitFor({ timeout: 80000 });
    console.log("Published and checked studio fixture");
  }
  assert.deepEqual(errors, []);
} finally {
  await browser?.close();
  await vite.close();
}
