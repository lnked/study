import { expect, test } from "vitest";
import { locales } from "../routes";
import { glossary } from "./glossary";

test.each(locales)(
  "all twenty glossary entries are distinct and preserve Go names in %s",
  (locale) => {
    const entries = glossary(locale);
    const names = entries.map(([key]) => key);
    expect(entries).toHaveLength(20);
    expect(new Set(names).size).toBe(20);
    expect(names.slice(0, 18)).toEqual(
      glossary("ru")
        .slice(0, 18)
        .map(([name]) => name),
    );
    for (const [name, text] of entries) {
      expect(name.trim()).not.toBe("");
      expect(text.trim()).not.toBe("");
      if (locale !== "ru") expect(name + text).not.toMatch(/[а-яё]/i);
    }
    const definitions = new Map(entries);
    expect(definitions.get("error")).toContain("Error() string");
    expect(definitions.get("rune")).toContain("int32");
    expect(definitions.get("bool")).toContain("true");
    expect(definitions.get("bool")).toContain("false");
  },
);
