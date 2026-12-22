import { chromium } from "playwright-core";
import { createServer } from "../web/node_modules/vite/dist/node/index.js";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
const { api, token, beginner, ids, runner } = JSON.parse(readFileSync(0, "utf8"));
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
  const student = await browser.newContext({ viewport: { width: 375, height: 820 } });
  await student.addCookies([
    { url: root, name: "study-dev", value: beginner, httpOnly: true, sameSite: "Strict" },
  ]);
  const fresh = await student.newPage();
  fresh.setDefaultTimeout(12000);
  await fresh.goto(root + "#home");
  await fresh.getByRole("button", { name: "Начать курс", exact: true }).first().click();
  for (const [id, index] of [
    ["print-line", 1],
    ["print-order", 0],
  ]) {
    await fresh.locator('[data-guide="' + id + '"]').waitFor();
    await fresh.locator(".practice-open").click();
    await fresh.locator(".practice input").nth(index).check();
    await fresh.locator(".practice button.primary").click();
    await fresh.locator(".practice [role=status] strong").waitFor();
    await fresh.locator(".practice button.link").click();
    await fresh.locator(".lesson-actions > button.primary").click();
    await fresh.locator(".finished .primary").click();
  }
  await fresh.locator(".task-list a").first().click();
  await fresh.getByRole("button", { name: "Код", exact: true }).click();
  const firstEditor = fresh.locator(".play-code .cm-content");
  await firstEditor.waitFor();
  if (runner) {
    const wrong = fresh.waitForResponse("**/assessment/submit", { timeout: 35000 });
    await fresh.locator(".play-actions button.link").click();
    assert.equal((await (await wrong).json()).correct, false);
    await fresh.getByRole("button", { name: "Задание", exact: true }).click();
    await fresh.locator(".hints button").first().click();
    await fresh.locator(".hints p").first().waitFor();
    await fresh.reload();
    await fresh.getByRole("button", { name: "Код", exact: true }).click();
    await firstEditor.fill('package main\nimport "fmt"\nfunc main(){fmt.Println("Билет №1")}');
    const graded = fresh.waitForResponse("**/assessment/submit", { timeout: 35000 });
    await fresh.locator(".play-actions button.link").click();
    assert.equal((await (await graded).json()).correct, true);
  }
  assert.match(fresh.url(), /#stage\/intro\/ticket/);
  if (runner) {
    for (const [id, output] of [
      ["station", "Лесная\nПуть 1"],
      ["quote", 'Книга 1 "Go"'],
      ["countdown", "3\n2\n1"],
      ["join", "1 Go"],
      ["space", "Глава 1\n\nСтарт"],
      ["path", "go\\lesson1"],
      ["final", "Рейс GO-101\nМесто 5A\nВыход 1"],
    ]) {
      await fresh.goto(root + "#stage/intro/" + id);
      await fresh.getByRole("button", { name: "Код", exact: true }).click();
      await firstEditor.fill(
        'package main\nimport "fmt"\nfunc main(){fmt.Println(' + JSON.stringify(output) + ")}",
      );
      const graded = fresh.waitForResponse("**/assessment/submit", { timeout: 35000 });
      await fresh.locator(".play-actions button.link").click();
      const reply = await (await graded).json();
      assert.equal(reply.correct, true, id);
      assert.equal(reply.assessment.passed, id === "final", id);
    }
    await fresh.goto(root + "#home");
    await fresh.reload();
    await fresh.locator(".bookmark button.primary").click();
    await fresh.locator('[data-guide="declare"]').waitFor();
    console.log("New student passed intro and opened variables after reload");
  }
  await student.close();
  console.log("New account reached the first task from both introductory lessons");
  const ctx = await browser.newContext({
    colorScheme: "dark",
    viewport: { width: 375, height: 820 },
  });
  const p = await ctx.newPage();
  const errors = [];
  p.on("pageerror", (e) => errors.push(e.message));
  p.setDefaultTimeout(12000);
  const toggle = p.locator(".theme-toggle:enabled");
  const language = p.locator(".header-tools select:enabled");
  async function checkTheme(dark) {
    await toggle.waitFor();
    assert.equal(
      await p.locator("html").evaluate((el) => el.classList.contains("study-dark")),
      dark,
    );
    assert.equal(await toggle.locator("svg:visible").count(), 1);
    assert.equal(await language.count(), 1);
  }
  await p.goto(root);
  await checkTheme(false);
  await toggle.click();
  await checkTheme(true);
  await p.evaluate(() => {
    localStorage.setItem("study:theme", "light");
    window.dispatchEvent(new PageTransitionEvent("pageshow", { persisted: true }));
  });
  await p.getByRole("button", { name: "Включить тёмную тему" }).waitFor();
  await checkTheme(false);
  await toggle.click();
  await p.emulateMedia({ colorScheme: "light" });
  await p.reload();
  await checkTheme(true);
  await language.selectOption("en");
  await p.waitForURL(root + "en/");
  await checkTheme(true);
  await language.selectOption("ru");
  await p.waitForURL(root);
  await p.goto(root + "login/");
  await checkTheme(true);
  await ctx.addCookies([
    { url: root, name: "study-dev", value: token, httpOnly: true, sameSite: "Strict" },
  ]);
  await p.goto(root + "#home");
  await p.reload();
  await p.locator(".map-title").waitFor();
  await checkTheme(true);
  const profile = p.getByRole("link", { name: "Аккаунт", exact: true });
  assert.equal(await profile.innerText(), "");
  assert.equal(await profile.locator("svg").count(), 1);
  await p.goto(root + "#settings");
  await p.locator("main.student form").first().waitFor();
  await checkTheme(true);
  assert.equal(await p.locator('input[name="theme"]').count(), 0);
  await toggle.click();
  await checkTheme(false);
  await p.emulateMedia({ colorScheme: "dark" });
  await p.reload();
  await p.locator("main.student form").first().waitFor();
  await checkTheme(false);
  await p.goto(root + "#stage/intro");
  const taskName = p.locator(".task-list a div").first();
  const original = await taskName.innerText();
  await language.selectOption("en");
  await p.waitForFunction(() => {
    const text = document.querySelector(".task-list a div")?.innerText;
    return text && !/[а-яё]/iu.test(text);
  });
  assert.doesNotMatch(await taskName.innerText(), /[а-яё]/iu);
  await language.selectOption("ru");
  await p.waitForFunction(
    (text) => document.querySelector(".task-list a div")?.innerText === text,
    original,
  );
  await p.setViewportSize({ width: 1280, height: 850 });
  await p.locator(".task-list a").first().click();
  const code = p.locator(".play-code .cm-content");
  await code.waitFor();
  const taskURL = p.url();
  const session = "**/api/v1/auth/session";
  let releaseSession;
  const gate = new Promise((resolve) => {
    releaseSession = resolve;
  });
  await p.route(session, async (route) => {
    await gate;
    await route.continue().catch(() => {});
  });
  const restoring = p.waitForRequest(session);
  await p.reload({ waitUntil: "domcontentloaded" });
  await restoring;
  assert.equal(
    await p.locator(".features").isVisible(),
    false,
    "guest home flashed while restoring the task",
  );
  releaseSession();
  await code.waitFor();
  await p.unroute(session);
  await p.evaluate(() => {
    const editor = document.querySelector(".play-code .cm-content");
    window.taskStayedMounted = true;
    new MutationObserver(() => {
      if (!editor.isConnected || document.querySelector(".features, .map-title"))
        window.taskStayedMounted = false;
    }).observe(document.body, { subtree: true, childList: true });
  });
  if (runner) {
    const run = p.waitForResponse("**/lessons/*/run", { timeout: 35000 });
    await p.locator(".play-actions button.primary").click();
    assert.equal((await run).status(), 200);
    await p.locator(".play-actions button.primary").waitFor();
  }
  const russian = await p.locator(".play-header h1").innerText();
  let releaseSubmit;
  const paused = new Promise((resolve) => {
    releaseSubmit = resolve;
  });
  const submit = "**/assessment/submit";
  await p.route(submit, async (route) => {
    const report = await p.request.get(root + "api/v1/stages/intro/assessment", {
      headers: { "X-Study-Locale": "ru" },
    });
    await paused;
    await route.fulfill({
      json: { assessment: await report.json(), status: "compile_error", output: "fixture" },
    });
  });
  const checking = p.waitForRequest(submit);
  await p.locator(".play-actions button.link").click();
  await checking;
  await language.selectOption("en");
  await p.waitForFunction(
    (old) => document.querySelector(".play-header h1")?.innerText !== old,
    russian,
  );
  const english = await p.locator(".play-header h1").innerText();
  const translated = p.waitForResponse("**/stages/intro/assessment");
  releaseSubmit();
  await translated;
  await p.locator(".play-actions button.primary").waitFor();
  await p.getByRole("heading", { name: english, exact: true }).waitFor();
  await p.unroute(submit);
  assert.equal(p.url(), taskURL);
  assert.equal(await p.evaluate(() => window.taskStayedMounted), true);
  await language.selectOption("ru");
  await p.setViewportSize({ width: 375, height: 820 });
  console.log(
    "Task restored without landing page; editor retained during run and delayed submission",
  );
  await p.goto(root + "#library");
  await p.getByRole("button", { name: "Словарь", exact: true }).click();
  await language.selectOption("en");
  await p.getByRole("button", { name: "Glossary", pressed: true }).waitFor();
  await language.selectOption("ru");
  console.log("Theme stable across guest, sign-in, profile, reload and OS changes");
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
      for (const selector of [".guide-question", ".prediction"]) {
        const block = p.locator(selector);
        const marks = new Set();
        for (const button of await block.locator("button").all()) {
          await button.click();
          const status = block.locator("[role=status]");
          assert((await status.innerText()).trim(), id);
          marks.add(await status.getAttribute("data-correct"));
        }
        assert.deepEqual(marks, new Set(["true", "false"]), id);
      }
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
  await toggle.click();
  await profile.click();
  await p.waitForURL(root + "login/");
  await checkTheme(true);
  await p.locator(".login-card button.link").click();
  await p.waitForURL(root);
  await checkTheme(true);
  await ctx.addInitScript(() =>
    Object.defineProperty(window, "localStorage", {
      get() {
        throw new DOMException("Blocked", "SecurityError");
      },
    }),
  );
  await p.reload();
  await checkTheme(false);
  await toggle.click();
  await checkTheme(true);
  assert.deepEqual(errors, []);
} finally {
  await browser?.close();
  await vite.close();
}
