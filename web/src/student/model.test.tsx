import { it, expect, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { diff, placeLink, week, student, type Profile } from "./model";
import { Dashboard } from "./Dashboard";
it("keeps local dates around midnight and fills empty days", () => {
  const now = new Date("2026-03-29T23:10:00Z");
  expect(week([], "Europe/Berlin", now).at(-1)).toEqual({ date: "2026-03-30", count: 0 });
  expect(week([{ date: "2026-03-29", count: 1 }], "America/New_York", now).at(-1)?.count).toBe(1);
});
it("links to a stable step and preserves unchanged edges", () => {
  expect(placeLink({ lessonId: "loop-sum", step: 3 })).toBe("#read/loop-sum/3");
  expect(diff("a\nb\nc", "a\nx\nc")).toEqual(["  a", "- b", "+ x", "  c"]);
  expect(diff("a", "a")).toEqual(["  a"]);
});
it("sends the signed-in address, not a supplied owner", async () => {
  const fetch = vi.fn().mockResolvedValue(Response.json({}));
  vi.stubGlobal("fetch", fetch);
  try {
    await student("one", "delete", { id: 1, email: "other" }, new AbortController().signal);
    expect(JSON.parse(fetch.mock.calls[0][1].body)).toEqual({ id: 1, email: "one" });
  } finally {
    vi.unstubAllGlobals();
  }
});
it("shows an empty week without inventing skills", () => {
  const profile: Profile = {
    activity: [],
    skills: [],
    reviews: [],
    bookmarks: [],
    notes: [],
    settings: {
      revision: 0,
      emailEnabled: false,
      theme: "light",
      weekdays: [],
      time: "19:00",
      timezone: "UTC",
    },
  };
  expect(
    renderToStaticMarkup(<Dashboard stages={[]} profile={profile} save={async () => true} />),
  ).toContain("Завершите первый этап");
});
