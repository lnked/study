import { isGuide, type Guide } from "./guide/model";
export type Step = {
  line: number;
  explanation: string;
  variables: { name: string; value: string }[];
  output: string;
};
export type Exercise = { question: string; choices: string[] };
export type Walkthrough = {
  guide?: Guide;
  readingNotes?: Record<string, string>;
  code: string;
  steps: Step[];
  mistake: string;
  exercise: Exercise;
};

function object(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null;
}
function text(value: unknown): value is string {
  return typeof value === "string" && value.trim().length > 0;
}
export function isWalkthrough(value: unknown): value is Walkthrough {
  if (!object(value) || !text(value.code) || !text(value.mistake)) return false;
  if (value.guide !== undefined && !isGuide(value.guide)) return false;
  if (
    value.readingNotes !== undefined &&
    (!object(value.readingNotes) || !Object.values(value.readingNotes).every(text))
  )
    return false;
  const { exercise, steps } = value;
  const lines = value.code.split("\n");
  return (
    object(exercise) &&
    text(exercise.question) &&
    Array.isArray(exercise.choices) &&
    exercise.choices.length >= 2 &&
    exercise.choices.every(text) &&
    Array.isArray(steps) &&
    steps.length > 0 &&
    steps.every(
      (step: unknown) =>
        object(step) &&
        typeof step.line === "number" &&
        Number.isInteger(step.line) &&
        text(lines[step.line - 1]) &&
        text(step.explanation) &&
        typeof step.output === "string" &&
        Array.isArray(step.variables) &&
        step.variables.every(
          (v: unknown) => object(v) && text(v.name) && typeof v.value === "string",
        ),
    )
  );
}
export function describeStep(step: Step) {
  const vars = step.variables.map(({ name, value }) => name + " = " + value).join(", ");
  return (
    "Строка " +
    step.line +
    ". " +
    step.explanation +
    " Переменные: " +
    (vars || "нет") +
    ". Вывод: " +
    (step.output || "пусто")
  );
}
