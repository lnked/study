import { request } from "../learning/progress";
export type Place = { lessonId: string; step: number };
export type Note = Place & { id: number; text: string };
export type Settings = {
  revision: number;
  theme: "system" | "light" | "dark";
  timezone: string;
  weekdays: number[];
  time: string;
  emailEnabled: boolean;
};
export type Profile = {
  skills: { stageId: string; title: string; earnedAt: string }[];
  activity: { date: string; count: number }[];
  reviews: { stageId: string; title: string; interval: number; date: string; due: boolean }[];
  bookmarks: Place[];
  notes: Note[];
  settings: Settings;
};
export type Attempt = {
  id: number;
  lessonId: string;
  stageId: string;
  taskId: string;
  variant: number;
  version: string;
  source: string;
  status: string;
  correct: boolean;
  createdAt: string;
};
export type HistoryPage = { attempts: Attempt[]; more: boolean };
export type Action = "note" | "delete" | "bookmark" | "review" | "settings";
export type Save = (action: Action, body: object) => Promise<boolean>;
export async function student<T extends Profile | HistoryPage>(
  email: string,
  path: Action | "read" | "history",
  body: object,
  signal: AbortSignal,
): Promise<T> {
  const res = await request("student/" + path, signal, { ...body, email });
  return res.json();
}
export function placeLink(p: Place) {
  return "#read/" + p.lessonId + "/" + p.step;
}
export function same(a: Place, b: Place) {
  return a.lessonId === b.lessonId && a.step === b.step;
}
export function week(
  activity: Profile["activity"],
  timezone: string,
  now = new Date(),
  length = 7,
) {
  const day = new Intl.DateTimeFormat("sv-SE", { timeZone: timezone }).format(now);
  return Array.from({ length }, (_, i) => {
    const date = new Date(Date.parse(day) + (i - length + 1) * 86400000).toISOString().slice(0, 10);
    return { date, count: activity.find((a) => a.date === date)?.count ?? 0 };
  });
}
// Keep long submissions bounded. Align unchanged edges, then compare the changed region.
export function diff(a: string, b: string) {
  const x = a.split("\n"),
    y = b.split("\n");
  let start = 0,
    end = 0;
  while (start < x.length && x[start] === y[start]) start++;
  while (
    end < Math.min(x.length, y.length) - start &&
    x[x.length - end - 1] === y[y.length - end - 1]
  )
    end++;
  return [
    ...x.slice(0, start).map((line) => "  " + line),
    ...x.slice(start, x.length - end).map((line) => "- " + line),
    ...y.slice(start, y.length - end).map((line) => "+ " + line),
    ...x.slice(x.length - end).map((line) => "  " + line),
  ];
}
