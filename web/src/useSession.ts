import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import { flushSync } from "react-dom";
import { session, type Account } from "./auth";

const changeKey = "study:session-change";

// Public change marker shared by tabs. It never authenticates a request.
export function sessionMarker() {
  try {
    return window.localStorage.getItem(changeKey);
  } catch {
    return null;
  }
}

export function useSession(preserveOnFocus = false) {
  const [checking, setChecking] = useState(false);
  const [account, setAccount] = useState<Account | null | undefined>();
  const [error, setError] = useState(false);
  const pending = useRef<AbortController | null>(null);
  const load = useCallback((keepLesson = false) => {
    pending.current?.abort();
    const controller = new AbortController();
    pending.current = controller;
    session(AbortSignal.any([controller.signal, AbortSignal.timeout(12000)]))
      .then((result) => {
        if (!controller.signal.aborted) {
          setChecking(false);
          setError(false);
          setAccount(result);
        }
      })
      .catch(() => {
        if (!controller.signal.aborted) {
          if (!keepLesson) {
            setChecking(false);
            setAccount(undefined);
          }
          setError(true);
        }
      });
  }, []);
  const refresh = useCallback(() => {
    setError(false);
    // Keep the guest form mounted when the user returns from checking email.
    setAccount((current) => (current === null ? null : undefined));
    load();
  }, [load]);
  useEffect(() => {
    function changed(event: StorageEvent) {
      if (event.key === changeKey) refresh();
    }
    load();
    window.addEventListener("storage", changed);
    return () => {
      pending.current?.abort();
      window.removeEventListener("storage", changed);
    };
  }, [load, refresh]);
  useLayoutEffect(() => {
    function focus() {
      if (!preserveOnFocus || !account) return refresh();
      setChecking(true);
      setError(false);
      load(true);
    }
    // A cached document can miss logout in another page, even in this tab.
    // Hide it before freezing. On restore commit the session guard before
    // revealing the document, keeping editors mounted behind the guard.
    function hide(event: PageTransitionEvent) {
      if (event.persisted) document.documentElement.hidden = true;
    }
    function restore(event: PageTransitionEvent) {
      if (!event.persisted) return;
      flushSync(focus);
      document.documentElement.hidden = false;
    }
    window.addEventListener("pagehide", hide);
    window.addEventListener("pageshow", restore);
    window.addEventListener("focus", focus);
    return () => {
      window.removeEventListener("pagehide", hide);
      window.removeEventListener("pageshow", restore);
      window.removeEventListener("focus", focus);
    };
  }, [load, refresh, preserveOnFocus, account]);
  useEffect(() => {
    if (!checking || !account) return;
    const resume = () => {
      setError(false);
      load(true);
    };
    window.addEventListener("online", resume);
    const timer = error ? window.setTimeout(resume, 5000) : undefined;
    return () => {
      window.removeEventListener("online", resume);
      window.clearTimeout(timer);
    };
  }, [checking, error, account, load]);
  function update(user: Account | null) {
    pending.current?.abort();
    setError(false);
    setChecking(false);
    setAccount(user);
    try {
      localStorage.setItem(changeKey, crypto.randomUUID());
    } catch {
      // Storage can be disabled. Focus and route changes still revalidate.
    }
  }
  return { account, checking, error, refresh, update };
}
