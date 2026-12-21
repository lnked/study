import { request } from "node:http";
import { homedir } from "node:os";
import { join } from "node:path";
import assert from "node:assert/strict";

const socketPath =
  process.env.STUDY_RUNNER_SOCKET || join(homedir(), ".local/run/study/runner.sock");

function call(path, body) {
  return new Promise((resolve, reject) => {
    const req = request(
      {
        socketPath,
        path,
        method: body ? "POST" : "GET",
        headers: { "content-type": "application/json" },
        signal: AbortSignal.timeout(65000),
      },
      async (res) => {
        try {
          let data = "";
          for await (const chunk of res) data += chunk;
          resolve({ status: res.statusCode, data: data && JSON.parse(data) });
        } catch (error) {
          reject(error);
        }
      },
    );
    req.on("error", reject);
    req.end(body && JSON.stringify(body));
  });
}
const before = (await call("/metrics")).data;
console.log(before);
if (process.argv.includes("--burst")) {
  assert.equal(before.active + before.waiting, 0, "Runner is busy");
  assert.equal(before.workers, 1, "Use an isolated single-worker runner");
  const started = performance.now();
  const results = await Promise.all(
    Array.from({ length: before.capacity + 2 }, () =>
      call("/run", {
        source:
          'package main\nimport ("fmt"; "time")\nfunc main(){ time.Sleep(100*time.Millisecond); fmt.Println("ok") }',
      }),
    ),
  );
  const after = (await call("/metrics")).data;
  console.log({ elapsedMs: Math.round(performance.now() - started), after });
  assert.equal(results.filter((r) => r.status === 429).length, 1);
  assert.equal(
    results.filter((r) => r.status === 200 && r.data.status === "ok" && r.data.output === "ok\n")
      .length,
    before.capacity + 1,
  );
  assert.equal(after.waiting + after.active, 0);
  assert.equal(after.rejected - before.rejected, 1);
  assert.equal(after.completed - before.completed, before.capacity + 1);
}
