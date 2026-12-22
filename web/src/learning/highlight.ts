import hljs from "highlight.js/lib/core";
import go from "highlight.js/lib/languages/go";

hljs.registerLanguage("go", go);

export function highlightGo(source: string) {
  return source
    .trimEnd()
    .split("\n")
    .map((line) => hljs.highlight(line, { language: "go" }).value);
}
