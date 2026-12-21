import { afterEach, expect, it, vi } from "vitest";
import { logout, sendCode, session, verify } from "./auth";

const email = "student@example.test";
afterEach(() => vi.unstubAllGlobals());

it("keeps secrets in the JSON body and only consumes the public account", async () => {
  const api = vi
    .fn()
    .mockResolvedValueOnce(new Response(null, { status: 204 }))
    .mockResolvedValueOnce(Response.json({ email, other: "ignored" }))
    .mockResolvedValueOnce(new Response(null, { status: 204 }));
  vi.stubGlobal("fetch", api);
  await sendCode(email);
  await expect(verify(email, "012345")).resolves.toEqual({ email });
  await logout();
  expect(
    api.mock.calls.map(([url, options]) => [url, options.method, JSON.parse(options.body)]),
  ).toEqual([
    ["/api/v1/auth/code", "POST", { email }],
    ["/api/v1/auth/verify", "POST", { email, code: "012345" }],
    ["/api/v1/auth/logout", "POST", {}],
  ]);
});
it("distinguishes anonymous users from network failures", async () => {
  vi.stubGlobal(
    "fetch",
    vi
      .fn()
      .mockResolvedValueOnce(new Response(null, { status: 401 }))
      .mockResolvedValueOnce(new Response(null, { status: 503 })),
  );
  const signal = new AbortController().signal;
  await expect(session(signal)).resolves.toBeNull();
  await expect(session(signal)).rejects.toThrow();
});
it("respects the server retry delay", async () => {
  vi.stubGlobal(
    "fetch",
    vi
      .fn()
      .mockResolvedValue(new Response(null, { status: 429, headers: { "Retry-After": "37" } })),
  );
  await expect(sendCode(email)).rejects.toMatchObject({ retryAfter: 37 });
});
it("rejects invalid codes and incomplete session data", async () => {
  vi.stubGlobal(
    "fetch",
    vi
      .fn()
      .mockResolvedValueOnce(new Response(null, { status: 400 }))
      .mockResolvedValueOnce(Response.json({})),
  );
  await expect(verify(email, "000000")).rejects.toThrow(/Код/);
  await expect(verify(email, "000000")).rejects.toThrow();
});
