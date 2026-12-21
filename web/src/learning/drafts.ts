import { CourseError, lessonPath, request } from "./progress";

export type Draft = { source: string; version: number };
export function isDraft(value: unknown): value is Draft {
  return (
    !!value &&
    typeof value === "object" &&
    "source" in value &&
    typeof value.source === "string" &&
    "version" in value &&
    typeof value.version === "number" &&
    Number.isSafeInteger(value.version) &&
    value.version >= 0
  );
}
export function tooLarge(source: string) {
  return new TextEncoder().encode(source).length > 32768;
}

export function draftApi(email: string, id: string) {
  const path = lessonPath(id) + "/draft";
  return async (signal: AbortSignal, draft?: Draft): Promise<Draft> => {
    const response = await request(
      path + (draft ? "" : "/read"),
      AbortSignal.any([signal, AbortSignal.timeout(12000)]),
      { email, ...draft },
    );
    const data: unknown = await response.json();
    if (
      !isDraft(data) ||
      tooLarge(data.source) ||
      (draft && (data.version !== draft.version + 1 || data.source !== draft.source))
    )
      throw new CourseError(502);
    return data;
  };
}

export async function hint(email: string, id: string, level: number, signal: AbortSignal) {
  const response = await request(lessonPath(id) + "/help", signal, { email, level });
  const data: unknown = await response.json();
  if (
    !data ||
    typeof data !== "object" ||
    !("text" in data) ||
    typeof data.text !== "string" ||
    !data.text.trim()
  )
    throw new CourseError(502);
  return data.text;
}

// Each tab owns its recovery buffer. A duplicated tab gets a snapshot, then
// diverges independently. Only the server arbitrates between different writers.
export function recovery(email: string, id: string, validSource?: (value: string) => boolean) {
  const key = JSON.stringify(["study:draft:1", email, id]);
  return {
    read() {
      try {
        const data: unknown = JSON.parse(sessionStorage.getItem(key) ?? "null");
        if (isDraft(data) && (!validSource || validSource(data.source))) return data;
      } catch {
        /* Private browsing may disable storage. */
      }
    },
    write(draft?: Draft) {
      try {
        if (draft) sessionStorage.setItem(key, JSON.stringify(draft));
        else sessionStorage.removeItem(key);
        return true;
      } catch {
        return false;
      }
    },
  };
}

type View = {
  source: string;
  status: "loading" | "ready" | "pending" | "saved" | "offline" | "conflict" | "large";
  remote?: Draft;
  local: boolean;
};

export class DraftSync {
  private current: Draft;
  private dirty: boolean;
  private running = false;
  private reconnected = false;
  private timer?: ReturnType<typeof setTimeout>;
  private controller = new AbortController();
  private state: View;
  constructor(
    private api: ReturnType<typeof draftApi>,
    private buffer: ReturnType<typeof recovery>,
    private notify: (view: View) => void,
    private expired: () => void,
    initial: string,
  ) {
    const copy = buffer.read();
    this.current = copy ?? { source: initial, version: 0 };
    this.dirty = !!copy;
    this.state = { source: this.current.source, status: "loading", local: true };
  }
  private show(status: View["status"], remote?: Draft) {
    this.state = { source: this.current.source, status, remote, local: this.state.local };
    this.notify(this.state);
  }
  private schedule() {
    clearTimeout(this.timer);
    if (tooLarge(this.current.source)) return this.show("large");
    this.show("pending");
    this.timer = setTimeout(() => void this.sync(), 550);
  }
  edit(source: string) {
    this.current = { source, version: this.current.version };
    this.dirty = true;
    this.state = { ...this.state, local: this.buffer.write(this.current) };
    if (this.state.remote) this.show("conflict", this.state.remote);
    else this.schedule();
  }
  resolve(useLocal: boolean) {
    const remote = this.state.remote;
    if (!remote) return;
    this.current = remote;
    if (useLocal) {
      const source = this.state.source;
      this.state = { ...this.state, remote: undefined };
      this.edit(source);
    } else this.accept(remote);
  }
  private accept(remote: Draft) {
    this.current = remote;
    this.dirty = false;
    this.state = { ...this.state, local: this.buffer.write() };
    this.show("saved");
  }
  private async reconcile(signal: AbortSignal) {
    const remote = await this.api(signal);
    if (signal.aborted) return;
    if (!this.dirty) {
      if (remote.version) this.accept(remote);
      else {
        if (remote.source) this.current = remote;
        this.show("ready");
      }
    } else if (remote.version && remote.source === this.current.source) this.accept(remote);
    else if (remote.version !== this.current.version) this.show("conflict", remote);
    else this.schedule();
  }
  async sync() {
    const { signal } = this.controller;
    if (signal.aborted || this.running || this.state.remote) return;
    clearTimeout(this.timer);
    this.running = true;
    try {
      if (this.state.status !== "pending") return await this.reconcile(signal);
      const sent = this.current;
      const saved = await this.api(signal, sent);
      if (signal.aborted) return;
      if (this.current.source === sent.source) this.accept(saved);
      else {
        this.current = { source: this.current.source, version: saved.version };
        this.state = { ...this.state, local: this.buffer.write(this.current) };
        this.schedule();
      }
    } catch (failure) {
      let error = failure;
      if (signal.aborted) return;
      if (error instanceof CourseError && error.status === 409) {
        try {
          return await this.reconcile(signal);
        } catch (e) {
          error = e;
        }
      }
      if (signal.aborted) return;
      if (error instanceof CourseError && [401, 403].includes(error.status)) this.expired();
      else this.show("offline");
    } finally {
      this.running = false;
      if (this.reconnected) {
        this.reconnected = false;
        if (!signal.aborted && this.state.status === "offline") void this.sync();
      }
    }
  }
  reconnect() {
    if (this.running) this.reconnected = true;
    else if (this.state.status === "offline") void this.sync();
  }
  close() {
    clearTimeout(this.timer);
    this.controller.abort();
  }
}
export type DraftView = View;
