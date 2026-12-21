import { expect, it } from "vitest";
import { activeDays } from "./Insights";
import { week } from "./model";
it("keeps a streak until the local day ends", () => {
  const days = [
    { date: "2025-12-31", count: 2 },
    { date: "2026-01-01", count: 1 },
  ];
  expect(activeDays(days, "2026-01-02")).toBe(2);
  expect(activeDays(days, "2026-01-03")).toBe(0);
  expect(week(days, "Asia/Tokyo", new Date("2025-12-31T23:00:00Z"), 35).at(-1)).toEqual(days[1]);
});
