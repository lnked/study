export type Frame = {
  line: number;
  caption: string;
  rows: { label: string; cells: string[] }[];
};
export type Diagram = { id: string; title: string; frames: Frame[] };
type Translation = {
  theory: string;
  practice: string;
  question: string;
  choices: string[];
  explanation: string;
  summary: string;
};
type ExperimentText = { why: string; how: string; experiment: string };
type Experiment = {
  answer: number;
  correct: number;
  example: string;
  outputs: string[];
  text: Record<string, ExperimentText>;
};
export type Guide = {
  experiment?: Experiment;
  traceText?: Record<string, { steps: string[]; mistake: string }>;
  translations?: Record<string, Translation>;
  id: string;
  sections: { id: string; title: string; text: string }[];
  example: string;
  question: string;
  choices: string[];
  explanation: string;
  summary: string;
  diagram?: Diagram;
};
const record = (v: unknown): v is Record<string, unknown> => typeof v === "object" && v !== null;
const text = (v: unknown): v is string => typeof v === "string" && v.trim().length > 0;
const id = (v: unknown) => text(v) && /^[a-z][a-z0-9-]*$/.test(v);

export function isGuide(g: unknown): g is Guide {
  if (
    !record(g) ||
    !id(g.id) ||
    !text(g.example) ||
    !text(g.summary) ||
    !text(g.question) ||
    !text(g.explanation) ||
    !Array.isArray(g.sections) ||
    g.sections.length < 2 ||
    !g.sections.every((s: unknown) => record(s) && id(s.id) && text(s.title) && text(s.text)) ||
    new Set(g.sections.map((s) => s.id)).size !== g.sections.length ||
    !Array.isArray(g.choices) ||
    g.choices.length !== 2 ||
    !g.choices.every(text) ||
    g.choices[0] === g.choices[1]
  )
    return false;
  if (
    g.translations !== undefined &&
    (!record(g.translations) ||
      !Object.values(g.translations).every(
        (v) =>
          record(v) &&
          text(v.theory) &&
          text(v.practice) &&
          text(v.question) &&
          text(v.explanation) &&
          text(v.summary) &&
          Array.isArray(v.choices) &&
          v.choices.length === 2 &&
          v.choices.every(text) &&
          v.choices[0] !== v.choices[1],
      ))
  )
    return false;
  if (
    g.traceText !== undefined &&
    (!record(g.traceText) ||
      !Object.values(g.traceText).every(
        (v) =>
          record(v) &&
          text(v.mistake) &&
          Array.isArray(v.steps) &&
          v.steps.length > 0 &&
          v.steps.every(text),
      ))
  )
    return false;
  const e = g.experiment;
  if (
    e !== undefined &&
    (!record(e) ||
      !text(e.example) ||
      !Array.isArray(e.outputs) ||
      e.outputs.length !== 2 ||
      !e.outputs.every(text) ||
      e.outputs[0] === e.outputs[1] ||
      (e.correct !== 0 && e.correct !== 1) ||
      (e.answer !== 0 && e.answer !== 1) ||
      !record(e.text) ||
      !record(e.text.ru) ||
      !Object.values(e.text).every(
        (t) => record(t) && text(t.why) && text(t.how) && text(t.experiment),
      ))
  )
    return false;
  const d = g.diagram;
  if (d === undefined) return true;
  const lines = g.example.split("\n");
  return (
    record(d) &&
    id(d.id) &&
    text(d.title) &&
    Array.isArray(d.frames) &&
    d.frames.length >= 3 &&
    d.frames.every(
      (f: unknown) =>
        record(f) &&
        typeof f.line === "number" &&
        Number.isInteger(f.line) &&
        text(lines[f.line - 1]) &&
        text(f.caption) &&
        Array.isArray(f.rows) &&
        f.rows.length > 0 &&
        f.rows.every(
          (r: unknown) =>
            record(r) &&
            text(r.label) &&
            Array.isArray(r.cells) &&
            r.cells.length > 0 &&
            r.cells.every(text),
        ),
    )
  );
}

export function describeFrame(frame: Frame) {
  return [
    "Строка " + frame.line + ".",
    frame.caption,
    ...frame.rows.map((row) => row.label + " — " + row.cells.join(", ") + "."),
  ].join(" ");
}

export type Playback = { index: number; playing: boolean };
export function playback(
  current: Playback,
  action: number | "toggle" | "tick" | "pause",
  last: number,
): Playback {
  if (action === "pause") return { ...current, playing: false };
  if (action === "toggle")
    return { index: current.index === last ? 0 : current.index, playing: !current.playing };
  if (action === "tick" && !current.playing) return current;
  const index = Math.max(0, Math.min(last, action === "tick" ? current.index + 1 : action));
  return { index, playing: action === "tick" && index < last };
}
