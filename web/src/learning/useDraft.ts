import { useEffect, useRef, useState } from "react";
import { DraftSync, draftApi, recovery, type DraftView } from "./drafts";

export function useDraft(
  email: string,
  id: string,
  initial: string,
  refresh: () => void,
  opened: boolean,
  api?: ReturnType<typeof draftApi>,
  validSource?: (value: string) => boolean,
) {
  const writer = useRef<DraftSync | null>(null);
  const [draft, setDraft] = useState<DraftView>({
    source: initial,
    status: "loading",
    local: true,
  });
  useEffect(() => {
    if (!opened) return;
    const sync = new DraftSync(
      api ?? draftApi(email, id),
      recovery(email, id, validSource),
      setDraft,
      refresh,
      initial,
    );
    writer.current = sync;
    void sync.sync();
    const retry = () => sync.reconnect();
    window.addEventListener("online", retry);
    return () => {
      window.removeEventListener("online", retry);
      sync.close();
      writer.current = null;
    };
  }, [email, id, initial, refresh, opened, api, validSource]);
  useEffect(() => {
    if (!["pending", "offline", "conflict", "large"].includes(draft.status)) return;
    function warn(e: BeforeUnloadEvent) {
      e.preventDefault();
      e.returnValue = true;
    }
    window.addEventListener("beforeunload", warn);
    return () => window.removeEventListener("beforeunload", warn);
  }, [draft.status]);
  return {
    draft,
    edit: (source: string) => writer.current?.edit(source),
    resolve: (local: boolean) => writer.current?.resolve(local),
    retry: () => void writer.current?.sync(),
  };
}
