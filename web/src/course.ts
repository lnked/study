export type Stage = { id: string; title: string };
export type Course = { version: string; modules: (Stage & { stages: Stage[] })[] };
export type CourseState = { status: "loading" | "error" } | { status: "ready"; course: Course };

export function named(item: unknown): item is Stage {
  return (
    typeof item === "object" &&
    item !== null &&
    "id" in item &&
    typeof item.id === "string" &&
    item.id.length > 0 &&
    "title" in item &&
    typeof item.title === "string" &&
    item.title.trim().length > 0
  );
}

export function parseCourse(value: unknown): Course {
  if (
    !value ||
    typeof value !== "object" ||
    !("version" in value) ||
    typeof value.version !== "string" ||
    !("modules" in value) ||
    !Array.isArray(value.modules) ||
    !value.modules.every(
      (unit: unknown) =>
        named(unit) && "stages" in unit && Array.isArray(unit.stages) && unit.stages.every(named),
    )
  ) {
    throw new Error("Некорректное оглавление");
  }
  return { version: value.version, modules: value.modules };
}

export async function fetchCourse(signal: AbortSignal) {
  const response = await fetch("/api/v1/course", { signal });
  if (!response.ok) throw new Error("Курс недоступен");
  return parseCourse(await response.json());
}

export function countLabel(n: number, forms: [string, string, string]) {
  const end = n % 10;
  const many = n % 100 >= 11 && n % 100 <= 14;
  return n + " " + forms[many ? 2 : end === 1 ? 0 : end >= 2 && end <= 4 ? 1 : 2];
}
