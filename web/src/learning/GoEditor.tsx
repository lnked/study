import { autocompletion, completeFromList } from "@codemirror/autocomplete";
import { setDiagnostics } from "@codemirror/lint";
import { useLayoutEffect, useRef, useImperativeHandle, type Ref } from "react";
import { EditorView, lineNumbers, highlightActiveLine, keymap } from "@codemirror/view";
import { EditorState, Compartment, Transaction } from "@codemirror/state";
import { go } from "@codemirror/lang-go";
import { history, defaultKeymap, historyKeymap } from "@codemirror/commands";
import { bracketMatching } from "@codemirror/language";
import { oneDark } from "@codemirror/theme-one-dark";

export type Navigation = { jump: (line: number) => void };
export default function GoEditor({
  source,
  onEdit,
  locked,
  ref,
  diagnostic,
  filename = "main.go",
}: {
  source: string;
  onEdit: (value: string) => void;
  locked: boolean;
  diagnostic?: string;
  filename?: string;
  ref: Ref<Navigation>;
}) {
  const host = useRef<HTMLDivElement>(null);
  const editor = useRef<EditorView | null>(null);
  const change = useRef(onEdit);
  const editable = useRef(new Compartment());
  const initial = useRef(source);
  useLayoutEffect(() => {
    change.current = onEdit;
  }, [onEdit]);
  useLayoutEffect(() => {
    const view = new EditorView({
      parent: host.current!,
      doc: initial.current,
      extensions: [
        go(),
        autocompletion({
          override: [
            completeFromList(
              "append bool break byte case chan close const continue default defer else error false float64 for func go if import int interface len make map nil package panic range return rune select string struct switch true type var"
                .split(" ")
                .map((label) => ({ label, type: "keyword" }))
                .concat(
                  [
                    "Println",
                    "Printf",
                    "Sprintf",
                    "Errorf",
                    "NewReader",
                    "Marshal",
                    "Unmarshal",
                    "Atoi",
                    "Itoa",
                    "Scan",
                    "Fscan",
                    "Scanln",
                    "Solve",
                  ].map((label) => ({ label, type: "function" })),
                ),
            ),
          ],
        }),
        oneDark,
        history(),
        lineNumbers(),
        highlightActiveLine(),
        bracketMatching(),
        keymap.of([...defaultKeymap, ...historyKeymap]),
        EditorView.contentAttributes.of({
          "aria-label": filename,
          autocapitalize: "off",
          spellcheck: "false",
        }),
        editable.current.of([]),
        EditorView.updateListener.of((update) => {
          if (
            update.docChanged &&
            !update.transactions.some((t) => t.annotation(Transaction.remote))
          )
            change.current(update.state.doc.toString());
        }),
      ],
    });
    editor.current = view;
    return () => {
      editor.current = null;
      view.destroy();
    };
  }, [filename]);
  useLayoutEffect(() => {
    const view = editor.current!;
    if (view.state.doc.toString() !== source)
      view.dispatch({
        changes: { from: 0, to: view.state.doc.length, insert: source },
        annotations: Transaction.remote.of(true),
      });
  }, [source, filename]);
  useLayoutEffect(() => {
    editor.current!.dispatch({
      effects: editable.current.reconfigure([
        EditorState.readOnly.of(locked),
        EditorView.editable.of(!locked),
      ]),
    });
  }, [locked, filename]);
  useLayoutEffect(() => {
    const view = editor.current!;
    const marks = (diagnostic ?? "").split("\n").flatMap((message) => {
      const m = message.match(/^(?:\.\/|\/work\/)?([a-z]+\.go):(\d+):/);
      if (!m || m[1] !== filename || +m[2] < 1 || +m[2] > view.state.doc.lines) return [];
      const { from, to } = view.state.doc.line(+m[2]);
      return [{ from, to, severity: "error" as const, message }];
    });
    view.dispatch(setDiagnostics(view.state, marks));
  }, [diagnostic, filename, source]);
  useImperativeHandle(
    ref,
    () => ({
      jump(line) {
        const view = editor.current!;
        if (line < 1 || line > view.state.doc.lines) return;
        const { from, to } = view.state.doc.line(line);
        view.dispatch({ selection: { anchor: from, head: to }, scrollIntoView: true });
        view.focus();
      },
    }),
    [],
  );
  return <div ref={host} className="go-editor" />;
}
