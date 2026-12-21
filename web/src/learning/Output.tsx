import { panelText } from "../i18n/panel";
import type { RunResult, TestReport } from "./progress";

export function diagnosticLine(output: string, source: string) {
  const match = output.match(/^(?:\.\/|\/work\/)?main\.go:(\d+):/m);
  const line = Number(match?.[1]);
  return line > 0 && line <= source.split("\n").length ? line : undefined;
}

export function compilerHint(output: string) {
  const hints = [
    [
      "imported and not used",
      panelText("Уберите лишний импорт или используйте пакет в программе."),
    ],
    [
      "declared and not used",
      panelText(
        "В Go локальную переменную нужно использовать. Проверьте, где читается её значение.",
      ),
    ],
    [
      "undefined:",
      panelText(
        "Проверьте написание имени, регистр букв и область видимости переменной или функции.",
      ),
    ],
    [
      "missing return",
      panelText(
        "Функция должна вернуть значение на каждом пути выполнения. Проверьте все ветки условия.",
      ),
    ],
    ["cannot use", panelText("Сравните тип значения с типом параметра или результата функции.")],
    [
      "no new variables",
      panelText("Для изменения уже объявленных переменных используйте = вместо :=."),
    ],
    ["invalid operation", panelText("Проверьте, что операция подходит для типов обоих операндов.")],
    ["syntax error", panelText("Проверьте скобки и запятые в указанной строке и строкой выше.")],
  ];
  return hints.find(([pattern]) => output.includes(pattern))?.[1];
}

function Checks({ report }: { report: TestReport }) {
  const count = report.passed.filter(Boolean).length;
  return (
    <section className="check-results" aria-label={panelText("Результаты тестов")}>
      <strong>
        {panelText("Пройдено")} {count} {panelText("из")} {report.total}
      </strong>
      <ol>
        {Array.from({ length: report.total }, (_, i) => {
          const passed = report.passed[i];
          const label = i === 0 ? panelText("Пример") : panelText("Скрытый тест") + " " + i;
          const state =
            passed === undefined
              ? panelText("без результата")
              : passed
                ? panelText("пройден")
                : panelText("не пройден");
          return (
            <li key={i} data-pass={String(passed)} aria-label={label + " — " + state}>
              <span aria-hidden="true">
                {passed === undefined ? "–" : passed ? "✓" : "×"}{" "}
                {i === 0 ? panelText("Пример") : i}
              </span>
            </li>
          );
        })}
      </ol>
      {report.passed.length === 1 && (
        <small>
          {panelText("Остальные результаты недоступны. Исправьте ошибку и повторите проверку.")}
        </small>
      )}
    </section>
  );
}

export function Output({
  source,
  result,
  message,
  jump,
}: {
  source: string;
  result?: RunResult;
  message: string;
  jump: (line: number) => void;
}) {
  const hint = result?.status === "compile_error" ? compilerHint(result.output) : undefined;
  const line =
    result?.status === "compile_error" ? diagnosticLine(result.output, source) : undefined;
  return (
    <div className="play-output" role="status">
      <strong>{panelText("Консоль")}</strong>
      <span>{message || panelText("Здесь появится результат")}</span>
      {hint && <p className="compiler-hint">{hint}</p>}
      {result?.checks && <Checks report={result.checks} />}
      {result?.correct === false && result.output !== result.expected ? (
        <dl>
          <dt>{panelText("Ввод")}</dt>
          <dd>{result.input || panelText("Без ввода")}</dd>
          <dt>{panelText("Ожидалось")}</dt>
          <dd>{JSON.stringify(result.expected)}</dd>
          <dt>{panelText("Получено")}</dt>
          <dd>{JSON.stringify(result.output)}</dd>
        </dl>
      ) : (
        result?.output && <pre>{result.output}</pre>
      )}
      {line && (
        <button onClick={() => jump(line)}>
          {panelText("К строке")} {line}
        </button>
      )}
    </div>
  );
}
