import { test } from "node:test";
import assert from "node:assert/strict";
import { createServer } from "node:net";
import { mkdtemp, stat, rm, writeFile, readFile } from "node:fs/promises";
import { join } from "node:path";
import { tmpdir } from "node:os";
import { configuration, checkPort } from "./local.mjs";
test("create private settings once, preserve existing data", async (t) => {
  const dir = await mkdtemp(join(tmpdir(), "study-test-"));
  t.after(() => rm(dir, { recursive: true }));
  const path = join(dir, ".env");
  const config = await configuration(path);
  assert.equal((await stat(path)).mode & 0o077, 0);
  assert.deepEqual(await configuration(path), config);
  await writeFile(path, "wrong=value");
  await assert.rejects(configuration(path));
  assert.equal(await readFile(path, "utf8"), "wrong=value");
});
test("refuse another instance", async (t) => {
  const server = createServer();
  await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));
  t.after(() => server.close());
  await assert.rejects(checkPort(server.address().port), /busy/);
});
import { localDocker } from "./docker-host.mjs";
test("refuses remote and ambiguous Docker destinations before starting services", () => {
  assert.throws(() => localDocker({}, () => "ssh://remote"));
  assert.throws(() => localDocker({ DOCKER_HOST: "tcp://example.test" }));
  assert.throws(() => localDocker({ DOCKER_HOST: "unix:///tmp/test", DOCKER_CONTEXT: "remote" }));
  assert.equal(
    localDocker({}, () => "unix:///tmp/local.sock"),
    "unix:///tmp/local.sock",
  );
});

test("backup reads only the database URL from .env and keeps the selected local Docker host", async (t) => {
  const { copyFile, mkdir } = await import("node:fs/promises");
  const { execFileSync } = await import("node:child_process");
  const dir = await mkdtemp(join(tmpdir(), "study-backup-"));
  t.after(() => rm(dir, { recursive: true, force: true }));
  await mkdir(join(dir, "scripts"));
  for (const name of ["backup.sh", "docker-host.mjs"]) {
    await copyFile(new URL(name, import.meta.url), join(dir, "scripts", name));
  }
  await writeFile(
    join(dir, ".env"),
    "STUDY_DATABASE_URL=postgres://localhost:55491/study_restore_42\nDOCKER_HOST=ssh://remote\n",
  );
  await writeFile(
    join(dir, "docker"),
    `#!/bin/sh
set -eu
test "$DOCKER_HOST" = unix:///tmp/local.sock
case "$*" in
  *pg_dump*" -d study_restore_42 "*) echo fixture ;;
  *pg_restore*) grep -q fixture ;;
  *) exit 1 ;;
esac
`,
    { mode: 0o700 },
  );
  const result = execFileSync("sh", ["scripts/backup.sh"], {
    cwd: dir,
    encoding: "utf8",
    env: {
      PATH: dir + ":" + process.env.PATH,
      DOCKER_HOST: "unix:///tmp/local.sock",
      STUDY_BACKUP_DIR: dir,
    },
  });
  assert.equal(await readFile(result.trim(), "utf8"), "fixture\n");
});
