import { expect, it } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { Output, compilerHint } from "./Output";
import type { RunResult } from "./progress";

function show(result: RunResult) {
  return renderToStaticMarkup(
    <Output
      source={"package main\nfunc main(){}"}
      message="Проверка"
      result={result}
      jump={() => {}}
    />,
  );
}
it("explains compiler errors while preserving the original and line navigation", () => {
  const view = show({ status: "compile_error", output: "./main.go:2:4: undefined: score" });
  expect(view).toContain("область видимости");
  expect(view).toContain("undefined: score");
  expect(view).toContain("К строке 2");
  expect(compilerHint("other")).toBeUndefined();
  expect(compilerHint("missing return")).toContain("вернуть");
});
it("distinguishes hidden failures from a public output mismatch", () => {
  const view = show({
    status: "ok",
    output: "6\n",
    expected: "6\n",
    correct: false,
    checks: { total: 3, passed: [true, false, true] },
  });
  expect(view).toContain("Пройдено 2 из 3");
  expect(view).toContain("Скрытый тест 1 — не пройден");
  expect(view).not.toContain("Ожидалось");
  const failed = show({
    status: "ok",
    output: "7\n",
    expected: "6\n",
    correct: false,
    checks: { total: 3, passed: [false] },
  });
  expect(failed).toContain("Ожидалось");
  expect(failed).toContain("Скрытый тест 2 — без результата");
});
