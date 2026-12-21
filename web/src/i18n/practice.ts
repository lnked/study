import type { Exercise } from "../learning/walkthrough";
import type { Locale } from "../routes";
import { ui } from "./study";

// Translate only the prose in an authorized question. Literal console output
// and the server's original option indices must be preserved.
export function localizedPractice(locale: Locale, id: string, exercise: Exercise): Exercise {
  if (locale === "ru") return exercise;
  const t = ui(locale);
  const question: Record<string, string> = {
    "print-line": t.quizLine + ' fmt.Println("Старт")?',
    "print-order": t.quizOrder,
    declare: t.quizDeclare,
    compare: t.quizCompare,
    "loop-sum": t.quizSum,
    "double-value": t.quizDouble,
    "safe-division": t.quizDivide,
  };
  const labels: Record<string, string> = {
    "Сначала 2, под ней 1": "2\n1",
    "Сначала 1, под ней 2": "1\n2",
    "21 в одной строке": "21",
    "Обе строки": t.both,
    "4 и nil": "4, nil",
    "4.5 и nil": "4.5, nil",
    "0 и ошибку": "0, error",
  };
  return {
    question: id.endsWith("-lab")
      ? t.quiz9
      : Object.hasOwn(question, id)
        ? question[id]
        : exercise.question,
    choices: exercise.choices.map((value) =>
      Object.hasOwn(labels, value) ? labels[value] : value,
    ),
  };
}
