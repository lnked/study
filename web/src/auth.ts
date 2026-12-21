import type { Locale } from "./routes";
import { ui } from "./i18n/study";
export type Account = { email: string };
export class AuthError extends Error {
  constructor(
    message: string,
    readonly retryAfter = 0,
  ) {
    super(message);
  }
}

async function request(action: string, body?: object, signal?: AbortSignal, locale: Locale = "ru") {
  const t = ui(locale);
  const response = await fetch("/api/v1/auth/" + action, {
    signal,
    cache: "no-store",
    ...(body && {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        ...(action === "code" ? { "X-Study-Locale": locale } : {}),
      },
      body: JSON.stringify(body),
    }),
  });
  if (response.status === 429) {
    const delay = Number(response.headers.get("Retry-After"));
    throw new AuthError(t.limited, delay > 0 ? delay : 60);
  }
  if (response.status === 401 && action === "session") return null;
  if (response.status === 400) throw new AuthError(action === "verify" ? t.invalid : t.badMail);
  if (!response.ok) throw new AuthError(t.unavailable);
  return response;
}

async function readAccount(response: Response): Promise<Account> {
  const data: unknown = await response.json();
  if (
    !data ||
    typeof data !== "object" ||
    !("email" in data) ||
    typeof data.email !== "string" ||
    !data.email
  )
    throw new Error("Нет адреса почты");
  return { email: data.email };
}

export async function session(signal: AbortSignal) {
  const result = await request("session", undefined, signal);
  return result ? readAccount(result) : null;
}
export async function sendCode(email: string, locale: Locale = "ru") {
  await request("code", { email }, undefined, locale);
}
export async function verify(email: string, code: string, locale: Locale = "ru") {
  const response = await request("verify", { email, code }, undefined, locale);
  if (!response) throw new Error("Нет сессии");
  return readAccount(response);
}
export async function logout(locale: Locale = "ru") {
  await request("logout", {}, undefined, locale);
}
