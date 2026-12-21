import { CourseError } from "../learning/progress";
import { panelText } from "../i18n/panel";
import { Suspense, useState } from "react";
import { GoEditor, failure } from "../learning/CodePanel";
import { work } from "../learning/work";
import type { Locale } from "../routes";
type Case = { input: string; expected: string };
export type Exercise = {
  title: string;
  prompt: string;
  starter: string;
  reference: string;
  cases: Case[];
};
export type StudentExercise = Pick<Exercise, "title" | "prompt" | "starter"> & { tests: number };
const blank = "package main\n\nfunc main() {\n\t// TODO\n}\n";
function move<T>(items: T[], index: number, delta: number) {
  const result = items.slice();
  result.splice(index + delta, 0, ...result.splice(index, 1));
  return result;
}
export function Exercises({
  items,
  change,
  disabled,
}: {
  items: Exercise[];
  change: (items: Exercise[]) => void;
  disabled: boolean;
}) {
  return (
    <fieldset className="studio-tasks" disabled={disabled}>
      <legend>
        {panelText("Задачи на Go ·")} {items.length} {panelText("из 6")}
      </legend>
      <p>
        {panelText(
          "Перед публикацией эталон запускается в песочнице на каждом тесте. Ученики видят только условие, заготовку и число проверок. Задачи не влияют на зачёт.",
        )}
      </p>
      {items.map((item, index) => {
        const update = (patch: Partial<Exercise>) =>
          change(items.map((x, i) => (i === index ? { ...x, ...patch } : x)));
        return (
          <details key={index}>
            <summary>
              {index + 1}. {item.title || panelText("Новая задача")}
            </summary>
            <div className="student-row">
              <button
                className="link"
                disabled={!index}
                onClick={() => change(move(items, index, -1))}
              >
                {panelText("Выше")}
              </button>
              <button
                className="link"
                disabled={index === items.length - 1}
                onClick={() => change(move(items, index, 1))}
              >
                {panelText("Ниже")}
              </button>
              <button
                className="link"
                onClick={() => {
                  if (confirm(panelText("Убрать задачу из этой версии?")))
                    change(items.filter((_, i) => i !== index));
                }}
              >
                {panelText("Удалить задачу")}
              </button>
            </div>
            {(["title", "prompt", "starter", "reference"] as const).map((field, i) => (
              <label key={field}>
                {
                  [
                    panelText("Название"),
                    panelText("Условие и формат ввода"),
                    panelText("Стартовый main.go"),
                    panelText("Эталонный main.go"),
                  ][i]
                }
                <textarea
                  rows={[1, 4, 7, 7][i]}
                  spellCheck={i < 2}
                  value={item[field]}
                  onChange={(e) => update({ [field]: e.target.value })}
                />
              </label>
            ))}
            {item.cases.map((test, n) => (
              <fieldset key={n}>
                <legend>
                  {panelText("Закрытый тест")} {n + 1}
                </legend>
                {(["input", "expected"] as const).map((field) => (
                  <label key={field}>
                    {field === "input" ? panelText("Ввод") : panelText("Ожидаемый вывод")}
                    <textarea
                      spellCheck={false}
                      rows={2}
                      value={test[field]}
                      onChange={(e) =>
                        update({
                          cases: item.cases.map((v, j) =>
                            j === n ? { ...v, [field]: e.target.value } : v,
                          ),
                        })
                      }
                    />
                  </label>
                ))}
                <button
                  className="link"
                  onClick={() => update({ cases: item.cases.filter((_, i) => i !== n) })}
                >
                  {panelText("Убрать тест")}
                </button>
              </fieldset>
            ))}
            <button
              className="link"
              disabled={item.cases.length >= 6}
              onClick={() => update({ cases: [...item.cases, { input: "", expected: "" }] })}
            >
              {panelText("Добавить тест")}
            </button>
          </details>
        );
      })}
      <button
        className="link"
        disabled={items.length >= 6}
        onClick={() =>
          change([
            ...items,
            {
              title: "",
              prompt: "",
              starter: blank,
              reference: blank,
              cases: [{ input: "", expected: "" }],
            },
          ])
        }
      >
        {panelText("Добавить задачу")}
      </button>
    </fieldset>
  );
}
type Result = { status: string; passed: number; total: number };
type Props = {
  email: string;
  lesson: string;
  locale: Locale;
  revision: number;
  index: number;
  item: StudentExercise;
};
export function StudentExercisePanel({ email, lesson, locale, revision, index, item }: Props) {
  const [source, edit] = useState(item.starter);
  const [message, say] = useState("");
  const [busy, lock] = useState(false);
  async function check() {
    lock(true);
    say(panelText("Проверяем…"));
    try {
      const r = await work<Result>(email, "exercise", {
        lesson,
        locale,
        revision,
        index,
        logic: source,
      });
      const status: Record<string, string> = {
        ok: panelText("Готово"),
        wrong: panelText("Вывод отличается"),
        compile_error: panelText("Код не компилируется"),
        runtime_error: panelText("Ошибка выполнения"),
        timeout: panelText("Время вышло"),
        output_limit: panelText("Слишком большой вывод"),
      };
      say(
        (status[r.status] ?? panelText("Ошибка")) + " · " + r.passed + panelText(" из ") + r.total,
      );
    } catch (e) {
      say(
        e instanceof CourseError && e.status === 409
          ? panelText("Задание изменилось. Скопируйте код и обновите урок.")
          : failure(e),
      );
    } finally {
      lock(false);
    }
  }
  return (
    <article className="extra-task">
      <h3>
        {index + 1}. {item.title}
      </h3>
      <p>{item.prompt}</p>
      <Suspense fallback={panelText("Открываем редактор…")}>
        <GoEditor
          ref={null}
          source={source}
          onEdit={(s) => {
            edit(s);
            say("");
          }}
          locked={busy}
        />
      </Suspense>
      <button className="primary" disabled={busy || !source.trim()} onClick={check}>
        {panelText("Проверить ·")} {item.tests}
      </button>{" "}
      <span role="status">{message}</span>
    </article>
  );
}
