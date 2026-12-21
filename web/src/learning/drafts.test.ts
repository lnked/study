import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { DraftSync, recovery, draftApi, tooLarge, type Draft, type DraftView } from "./drafts";
import { CourseError } from "./progress";
import { diagnosticLine } from "./Output";

beforeEach(() => vi.useFakeTimers());
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

function fixture(copy?: Draft) {
  let local = copy;
  let view: DraftView;
  const buffer = {
    read: () => local,
    write: (value?: Draft) => {
      local = value;
      return true;
    },
  };
  const api = vi.fn<ReturnType<typeof draftApi>>();
  const expired = vi.fn();
  const writer = new DraftSync(
    api,
    buffer,
    (state) => {
      view = state;
    },
    expired,
    "sample",
  );
  return { api, writer, expired, view: () => view, local: () => local };
}
it("saves the next edit against the version acknowledged in flight", async () => {
  const { writer, local, api } = fixture();
  let finish!: (value: Draft) => void;
  api.mockReturnValueOnce(
    new Promise((resolve) => {
      finish = resolve;
    }),
  );
  writer.edit("a");
  const saving = writer.sync();
  writer.edit("b");
  await vi.advanceTimersByTimeAsync(800);
  expect(api).toHaveBeenCalledTimes(1);
  finish({ source: "a", version: 1 });
  await saving;
  expect(local()).toEqual({ source: "b", version: 1 });
  api.mockResolvedValueOnce({ source: "b", version: 2 });
  await vi.advanceTimersByTimeAsync(600);
  expect(api.mock.calls[1][1]).toEqual({ source: "b", version: 1 });
  expect(local()).toBeUndefined();
});
it("recovers an empty file after a lost response without writing twice", async () => {
  const { writer, local, api, view } = fixture({ source: "", version: 3 });
  api.mockResolvedValueOnce({ source: "", version: 4 });
  await writer.sync();
  expect(view()).toMatchObject({ source: "", status: "saved" });
  expect(local()).toBeUndefined();
  expect(api).toHaveBeenCalledTimes(1);
});
it("retains both versions until an explicit choice and detects a second conflict", async () => {
  const { writer, local, api, view } = fixture();
  writer.edit("mine");
  api
    .mockRejectedValueOnce(new CourseError(409))
    .mockResolvedValueOnce({ source: "theirs", version: 2 });
  await writer.sync();
  expect(view()).toMatchObject({
    status: "conflict",
    source: "mine",
    remote: { source: "theirs" },
  });
  writer.edit("merged");
  await vi.advanceTimersByTimeAsync(600);
  expect(api).toHaveBeenCalledTimes(2);
  writer.resolve(true);
  expect(local()).toEqual({ source: "merged", version: 2 });
  api
    .mockRejectedValueOnce(new CourseError(409))
    .mockResolvedValueOnce({ source: "new", version: 3 });
  await writer.sync();
  expect(view().status).toBe("conflict");
  writer.resolve(false);
  expect(view().source).toBe("new");
  expect(local()).toBeUndefined();
});
it("does not lose an edit on failure, expiry or unmount", async () => {
  const { writer, local, api, view, expired } = fixture();
  writer.edit("pending");
  api.mockRejectedValueOnce(new Error());
  await writer.sync();
  expect(view().status).toBe("offline");
  api.mockRejectedValueOnce(new CourseError(403));
  await writer.sync();
  expect(expired).toHaveBeenCalledOnce();
  writer.close();
  expect(local()?.source).toBe("pending");
});
it("separates lessons and accounts and tolerates disabled storage", () => {
  const map = new Map();
  vi.stubGlobal("sessionStorage", { getItem: map.get.bind(map), setItem: map.set.bind(map) });
  const a = recovery("alice", "one");
  expect(a.write({ source: "private", version: 1 })).toBe(true);
  expect(recovery("bob", "one").read()).toBeUndefined();
  expect(recovery("alice", "two").read()).toBeUndefined();
  expect(a.read()?.source).toBe("private");
  vi.stubGlobal("sessionStorage", null);
  expect(a.write()).toBe(false);
});
it("rejects malformed or unrelated acknowledgements", async () => {
  const api = draftApi("alice", "one");
  vi.stubGlobal(
    "fetch",
    vi.fn().mockResolvedValueOnce(Response.json({ version: 1, source: "different" })),
  );
  await expect(
    api(new AbortController().signal, { version: 0, source: "mine" }),
  ).rejects.toMatchObject({ status: 502 });
  expect(tooLarge("я".repeat(16385))).toBe(true);
});
it("links compiler output only to an existing editor line", () => {
  expect(diagnosticLine("# command-line-arguments\n./main.go:2:4: undefined", "a\nb")).toBe(2);
  expect(diagnosticLine("main.go:3:4: undefined", "a\nb")).toBeUndefined();
  expect(diagnosticLine("other.go:1:4: undefined", "a")).toBeUndefined();
});
it("remembers a reconnect while the previous write is still failing", async () => {
  const { writer, api, view } = fixture();
  writer.edit("offline");
  api.mockRejectedValueOnce(new Error()).mockResolvedValueOnce({ source: "offline", version: 1 });
  const saving = writer.sync();
  writer.reconnect();
  await saving;
  await vi.advanceTimersByTimeAsync(1);
  expect(api).toHaveBeenCalledTimes(2);
  expect(view()).toMatchObject({ status: "saved", source: "offline" });
});
