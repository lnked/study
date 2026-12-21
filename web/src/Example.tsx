import { useState, useSyncExternalStore } from "react";
import type { Locale } from "./routes";
import { copy } from "./i18n";
import { Play, RotateCcw } from "lucide-react";

// Keep the initial client render identical to the disabled static controls.
const subscribe = () => () => {};
export function useHydrated() {
  return useSyncExternalStore(
    subscribe,
    () => true,
    () => false,
  );
}

const greeting = "Привет, Go!";
export function Example({ locale = "ru" }: { locale?: Locale }) {
  const t = copy(locale);
  const hydrated = useHydrated();
  const [message, setMessage] = useState(greeting);
  const [output, setOutput] = useState<string | null>(null);

  return (
    <form
      className="example"
      onSubmit={(event) => {
        event.preventDefault();
        setOutput(message);
      }}
    >
      <div className="screen">
        <div className="toolbar">
          <span className="dots" aria-hidden="true">
            <i />
            <i />
            <i />
          </span>
          main.go
          <button disabled={!hydrated}>
            <Play size={15} />
            {t.show}
          </button>
        </div>
        <label className="message">
          {t.message}{" "}
          <input
            disabled={!hydrated}
            aria-label={t.message}
            spellCheck={false}
            value={message}
            maxLength={60}

            onChange={(event) => {
              setMessage(event.target.value);
              setOutput(null);
            }}
          />
        </label>
        <GoSample message={message} />
        <div className="console">
          <div>{t.output}</div>
          <output>{output === null ? t.showTip : output + "\n"}</output>
        </div>
      </div>
      <div className="caption">
        <span>{t.caption}</span>
        <button
          disabled={!hydrated}
          type="button"
          aria-label={t.reset}
          title={t.reset}
          onClick={() => {
            setMessage(greeting);
            setOutput(null);
          }}
        >
          <RotateCcw size={17} />
        </button>
      </div>
    </form>
  );
}

export function GoSample({ message }: { message: string }) {
  return (
    <code className="code">
      <span>
        <b>package</b> main
      </span>
      <span />
      <span>
        <b>import</b> <em>"fmt"</em>
      </span>
      <span />
      <span>
        <b>func</b> main() {"{"}
      </span>
      <span>
        {"    "}fmt.Println(<em>{JSON.stringify(message)}</em>)
      </span>
      <span>{"}"}</span>
    </code>
  );
}
