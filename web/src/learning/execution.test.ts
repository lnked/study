import { afterEach, it, expect, vi } from "vitest";
import { execute } from "./progress";
afterEach(() => vi.unstubAllGlobals());

it("binds checks to the opened lesson with cancellation", async () => {
  const api = vi
    .fn()
    .mockResolvedValueOnce(Response.json({ status: "ok", output: "42\n" }))
    .mockResolvedValueOnce(
      Response.json({ status: "ok", correct: false, input: "", expected: "42\n", output: "24\n" }),
    );
  vi.stubGlobal("fetch", api);
  const signal = new AbortController().signal;
  await expect(execute("one", "package main", "run", signal, "test")).resolves.toEqual({
    status: "ok",
    output: "42\n",
  });
  await expect(execute("one", "package main", "check", signal, "test")).resolves.toMatchObject({
    correct: false,
  });
  for (const action of ["run", "check"])
    expect(api).toHaveBeenCalledWith(
      "/api/v1/lessons/one/" + action,
      expect.objectContaining({
        signal,
        method: "POST",
        body: JSON.stringify({
          source: "package main",
          email: action === "check" ? "test" : undefined,
        }),
      }),
    );
});
it.each(["timeout", "output_limit", "compile_error", "runtime_error"])(
  "shows %s instead of a verdict",
  async (status) => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(Response.json({ status, output: "diagnostic" })),
    );
    await expect(
      execute("one", "src", "check", new AbortController().signal, "test"),
    ).resolves.toEqual({
      status,
      output: "diagnostic",
    });
  },
);
it.each([401, 403, 429, 503])("propagates %i without a local fallback", async (status) => {
  const api = vi.fn().mockResolvedValue(new Response(null, { status }));
  vi.stubGlobal("fetch", api);
  await expect(
    execute("one", "src", "run", new AbortController().signal, "test"),
  ).rejects.toMatchObject({
    status,
  });
  expect(api).toHaveBeenCalledTimes(1);
});
it("rejects invalid check responses", async () => {
  vi.stubGlobal(
    "fetch",
    vi.fn().mockResolvedValue(Response.json({ status: "ok", output: "not a verdict" })),
  );
  await expect(
    execute("one", "src", "check", new AbortController().signal, "test"),
  ).rejects.toMatchObject({
    status: 502,
  });
});
