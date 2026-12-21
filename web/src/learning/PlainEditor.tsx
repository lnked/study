import { useImperativeHandle, useRef, type ComponentProps } from "react";
import type GoEditor from "./GoEditor";

// The editor bundle might be unavailable when the lesson is already open.
export function PlainEditor({ ref, source, onEdit, locked }: ComponentProps<typeof GoEditor>) {
  const field = useRef<HTMLTextAreaElement>(null);
  useImperativeHandle(
    ref,
    () => ({
      jump(line) {
        const lines = source.split("\n");
        if (line < 1 || line > lines.length) return;
        const from = lines.slice(0, line - 1).reduce((sum, text) => sum + text.length + 1, 0);
        field.current?.focus();
        field.current?.setSelectionRange(from, from + lines[line - 1].length);
      },
    }),
    [source],
  );
  return (
    <>
      <p className="plain-notice">Подсветка недоступна. Можно продолжить в текстовом режиме.</p>
      <textarea
        aria-label="main.go"
        ref={field}
        value={source}
        onChange={(event) => onEdit(event.target.value)}
        readOnly={locked}
        rows={10}
        spellCheck={false}
        autoCapitalize="off"
      />
    </>
  );
}
