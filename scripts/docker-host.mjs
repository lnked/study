import { execFileSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import { resolve } from "node:path";
export function localDocker(
  env = process.env,
  inspect = () =>
    execFileSync("docker", ["context", "inspect", "--format", "{{.Endpoints.docker.Host}}"], {
      encoding: "utf8",
    }).trim(),
) {
  const host = env.DOCKER_HOST || inspect();
  if (!/^unix:\/\/\/[^\r\n]+$/.test(host) || (env.DOCKER_CONTEXT && env.DOCKER_HOST))
    throw Error("Select one local Docker Unix socket before starting study");
  return host;
}
if (resolve(process.argv[1]) === fileURLToPath(import.meta.url))
  process.stdout.write(localDocker());
