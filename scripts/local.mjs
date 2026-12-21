import { localDocker } from "./docker-host.mjs";
import { spawn } from "node:child_process";
import { randomBytes } from "node:crypto";
import { readFile, mkdtemp, writeFile, rm, stat } from "node:fs/promises";
import { createServer } from "node:net";
import { join, resolve } from "node:path";
import { setTimeout as wait } from "node:timers/promises";
import { parseEnv } from "node:util";
import { fileURLToPath } from "node:url";

export async function configuration(path) {
  const password = randomBytes(24).toString("hex");
  const contents = [
    "STUDY_DB_PASSWORD=" + password,
    "STUDY_DATABASE_URL=postgres://study:" + password + "@127.0.0.1:55491/study?sslmode=disable",
    "STUDY_AUTH_SECRET=" + randomBytes(32).toString("hex"),
    "STUDY_DEV=true",
    "STUDY_SMTP_ADDR=127.0.0.1:10291",
    "STUDY_ORIGIN=http://127.0.0.1:5191",
    "",
  ].join("\n");
  try {
    await writeFile(path, contents, { mode: 0o600, flag: "wx" });
  } catch (e) {
    if (e.code !== "EEXIST") throw e;
  }
  const env = parseEnv(await readFile(path, "utf8"));
  const db = new URL(env.STUDY_DATABASE_URL);
  if (
    env.STUDY_DEV !== "true" ||
    env.STUDY_ORIGIN !== "http://127.0.0.1:5191" ||
    env.STUDY_SMTP_ADDR !== "127.0.0.1:10291" ||
    !env.STUDY_AUTH_SECRET ||
    !env.STUDY_DB_PASSWORD ||
    db.host !== "127.0.0.1:55491" ||
    db.search !== "?sslmode=disable" ||
    !/^\/study[a-z0-9_]*$/.test(db.pathname) ||
    decodeURIComponent(db.password) !== env.STUDY_DB_PASSWORD
  )
    throw Error("Check local study .env (see README)");
  return env;
}
export function checkPort(port) {
  return new Promise((ok, fail) => {
    const server = createServer();
    server.once("error", () =>
      fail(Error("Port " + port + " is busy. Stop the previous study instance first.")),
    );
    server.listen(port, "127.0.0.1", () => server.close(ok));
  });
}
async function local() {
  process.chdir(fileURLToPath(new URL("../", import.meta.url)));
  for (const port of [8091, 5191]) await checkPort(port);
  const dockerHost = localDocker();
  const config = await configuration(".env");
  const smoke = process.argv.includes("--smoke");
  if (
    [config.STUDY_TELEGRAM_BOT, config.STUDY_TELEGRAM_BOT_ID, config.STUDY_TELEGRAM_TOKEN].some(
      Boolean,
    ) &&
    (!config.STUDY_TELEGRAM_BOT ||
      !config.STUDY_TELEGRAM_TOKEN ||
      !/^\d+$/.test(config.STUDY_TELEGRAM_BOT_ID ?? ""))
  )
    throw Error("Set all three Telegram variables, or leave them unset");
  const dir = await mkdtemp("/tmp/study-");
  const socket = join(dir, "run.sock");
  const active = new Set();
  let stopping = false;
  const stop = () => {
    stopping = true;
    for (const child of active) child.kill("SIGTERM");
  };
  process.once("SIGINT", stop);
  process.once("SIGTERM", stop);
  const base = { ...process.env, GOMAXPROCS: "1", GOFLAGS: "-p=1" };
  for (const key of Object.keys(base)) if (key.startsWith("STUDY_")) delete base[key];
  delete base.DOCKER_CONTEXT;
  delete base.BUILDX_BUILDER;
  delete base.BUILDKIT_HOST;
  delete base.COMPOSE_FILE;
  delete base.COMPOSE_PROJECT_NAME;
  base.DOCKER_HOST = dockerHost;
  function start(name, args, env = base, cwd = ".") {
    if (stopping) throw Error("Stopped");
    const child = spawn(name, args, { cwd, env, stdio: "inherit" });
    active.add(child);
    child.done = new Promise((resolve) => {
      child.once("error", () => resolve(1));
      child.once("exit", (code) => resolve(code ?? 1));
    }).finally(() => active.delete(child));
    return child.done;
  }
  async function run(...args) {
    if (await start(...args)) throw Error(args[0] + " failed");
  }
  async function ready(check) {
    for (let attempt = 0; attempt < 100 && !stopping; attempt++) {
      try {
        if (await check()) return;
      } catch {}
      await wait(200);
    }
    throw Error("Service failed to start");
  }
  try {
    await run("bun", ["install", "--frozen-lockfile"]);
    await run(
      "docker",
      [
        "compose",
        "--env-file",
        "/dev/null",
        "-f",
        "compose.yaml",
        "up",
        "-d",
        "--no-recreate",
        "--wait",
      ],
      {
        ...base,
        STUDY_DB_PASSWORD: config.STUDY_DB_PASSWORD,
      },
    );
    await run("docker", [
      "build",
      "--builder",
      "default",
      "--network=none",
      "-t",
      "study-sandbox:local",
      "sandbox",
    ]);
    for (const name of ["runner", "server", "reminders"])
      await run("go", ["build", "-o", join(dir, name), "./cmd/" + name], base, "api");
    const common = { HOME: base.HOME, PATH: base.PATH, GOMAXPROCS: "1" };
    const running = [];
    function supervise(...args) {
      running.push(
        start(...args).then(() => {
          if (!stopping) {
            process.exitCode = 1;
            console.error(args[0] + " exited");
            stop();
          }
        }),
      );
    }
    supervise(join(dir, "runner"), [], {
      ...common,
      DOCKER_HOST: dockerHost,
      STUDY_RUNNER_SOCKET: socket,
      STUDY_WORKERS: config.STUDY_WORKERS || "1",
    });
    await ready(async () => (await stat(socket)).isSocket());
    const { STUDY_TELEGRAM_TOKEN, ...api } = config;
    supervise(join(dir, "server"), [], { ...common, ...api, STUDY_RUNNER_SOCKET: socket });
    await ready(async () => (await fetch("http://127.0.0.1:8091/api/v1/course")).ok);
    if (!smoke) supervise(join(dir, "reminders"), ["-watch"], { ...common, ...config });
    supervise(process.execPath, [resolve("web/node_modules/vite/bin/vite.js")], base, "web");
    await ready(async () => (await fetch("http://127.0.0.1:5191/api/v1/course")).ok);
    console.log("study http://127.0.0.1:5191/ • Mailpit http://127.0.0.1:8029/ • Ctrl+C to stop");
    console.log("STUDY_RUNNER_SOCKET=" + socket + " node scripts/check-runner.mjs");
    if (smoke) {
      await run(process.execPath, ["scripts/check-runner.mjs"], {
        ...common,
        STUDY_RUNNER_SOCKET: socket,
      });
      const site = await fetch("http://127.0.0.1:5191/");
      if (!site.ok || !(await site.text()).includes("study")) throw Error("Frontend unavailable");
      stop();
    }
    await Promise.all(running);
  } catch (e) {
    if (!stopping) throw e;
  } finally {
    stop();
    await Promise.all([...active].map((child) => child.done));
    await rm(dir, { recursive: true, force: true });
  }
}
if (resolve(process.argv[1]) === fileURLToPath(import.meta.url))
  local().catch((e) => {
    console.error(e instanceof TypeError ? "Check the study .env file" : e.message);
    process.exitCode = 1;
  });
