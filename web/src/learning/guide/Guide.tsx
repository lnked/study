import { panelText } from "../../i18n/panel";
import type { Locale } from "../../routes";
import { ui } from "../../i18n/study";
import { useEffect, useState } from "react";
import { ArrowLeft, ArrowRight, Pause, Play, RotateCcw } from "lucide-react";
import { describeFrame, playback, type Diagram, type Guide } from "./model";

function Code({ example, line, locale }: { example: string; line?: number; locale: Locale }) {
  return (
    <pre className="guide-code" tabIndex={0} aria-label={locale === "ru" ? "Фрагмент Go" : "Go"}>
      <code>
        {example.split("\n").map((source, i) => (
          <span key={i} aria-current={line === i + 1 ? "step" : undefined}>
            <span aria-hidden="true">{i + 1}</span>
            {source}
            {"\n"}
          </span>
        ))}
      </code>
    </pre>
  );
}

export function DiagramPlayer({
  diagram: source,
  example,
  locale = "ru",
}: {
  diagram: Diagram;
  example: string;
  locale?: Locale;
}) {
  const t = ui(locale);
  const tr = (text: string) => panelText(text, locale);
  const diagram =
    locale === "ru"
      ? source
      : {
          ...source,
          title: tr(source.title),
          frames: source.frames.map((f) => ({
            ...f,
            caption: tr(f.caption),
            rows: f.rows.map((r) => ({ label: tr(r.label), cells: r.cells.map(tr) })),
          })),
        };
  const last = diagram.frames.length - 1;
  const [state, set] = useState({ index: 0, playing: false });
  const [delay, setDelay] = useState(3000);
  const { index, playing } = state;
  const frame = diagram.frames[index];
  const previous = diagram.frames[index - 1];
  function move(to: number) {
    set((s) => playback(s, to, last));
  }
  useEffect(() => {
    if (!playing) return;
    const timer = window.setTimeout(() => set((s) => playback(s, "tick", last)), delay);
    function pause() {
      set((s) => playback(s, "pause", last));
    }
    document.addEventListener("visibilitychange", pause);
    return () => {
      window.clearTimeout(timer);
      document.removeEventListener("visibilitychange", pause);
    };
  }, [delay, playing, index, last]);
  return (
    <section className="diagram" aria-label={diagram.title} data-diagram={diagram.id}>
      <h3 lang={locale}>{diagram.title}</h3>
      <div className="guide-panes">
        <Code locale={locale} example={example} line={frame.line} />
        <div className="diagram-state">
          <div className="step-label">
            <span>
              {t.frame} {index + 1} {t.of} {last + 1}
            </span>
            <span>
              {t.line} {frame.line}
            </span>
          </div>
          <dl lang={locale}>
            {frame.rows.map((row, r) => (
              <div key={row.label}>
                <dt>{row.label}</dt>
                <dd>
                  {row.cells.map((cell, c) => {
                    const changed = previous && previous.rows[r]?.cells[c] !== cell;
                    return (
                      <span key={c} className={changed ? "changed" : undefined}>
                        {changed && <span className="sr-only">{t.changed} </span>}
                        {cell}
                      </span>
                    );
                  })}
                </dd>
              </div>
            ))}
          </dl>
          <p lang={locale}>{frame.caption}</p>
          <span role="status" className="sr-only" aria-atomic="true">
            {t.frame} {index + 1} {t.of} {last + 1}. {describeFrame(frame)}
          </span>
        </div>
      </div>
      <div className="diagram-controls" role="group" aria-label={t.controls}>
        <button aria-label={t.prevFrame} disabled={index === 0} onClick={() => move(index - 1)}>
          <ArrowLeft size={18} />
        </button>
        <button className="primary" onClick={() => set((s) => playback(s, "toggle", last))}>
          {playing ? <Pause size={16} /> : <Play size={16} />}
          {playing ? t.pause : t.play}
        </button>
        <button aria-label={t.nextFrame} disabled={index === last} onClick={() => move(index + 1)}>
          <ArrowRight size={18} />
        </button>
        <button aria-label={t.resetScheme} onClick={() => move(0)}>
          <RotateCcw size={16} />
          {t.clear}
        </button>
        <label>
          {t.speed}
          <select value={delay} onChange={(e) => setDelay(Number(e.currentTarget.value))}>
            <option value={6000}>0,5×</option>
            <option value={3000}>1×</option>
            <option value={1500}>2×</option>
          </select>
        </label>
      </div>
      <label className="diagram-range">
        {t.pickFrame}
        <input
          type="range"
          min={1}
          max={last + 1}
          value={index + 1}
          aria-valuetext={`${t.frame} ${index + 1} ${t.of} ${last + 1}`}
          onChange={(e) => move(Number(e.currentTarget.value) - 1)}
        />
      </label>
    </section>
  );
}

export function LessonGuide({ guide, locale = "ru" }: { guide: Guide; locale?: Locale }) {
  const translation = guide.translations?.[locale];
  const lang = translation ? locale : "ru";
  const t = ui(lang);
  const content = translation ?? guide;
  const sections = translation
    ? [
        { id: "concept", title: t.concept, text: translation.theory },
        { id: "practice", title: t.practice, text: translation.practice },
      ]
    : guide.sections;
  const [choice, choose] = useState<number>();
  return (
    <section lang={lang} className="lesson-guide" aria-label={t.guide} data-guide={guide.id}>
      <div className="guide-panes">
        {sections.map((section) => (
          <div key={section.id} data-section={section.id}>
            <h2>{section.title}</h2>
            <p>{section.text}</p>
          </div>
        ))}
      </div>
      <div className="guide-example">
        <div className="eyebrow">{t.snippet}</div>
        {guide.diagram ? (
          <DiagramPlayer locale={lang} diagram={guide.diagram} example={guide.example} />
        ) : (
          <Code locale={lang} example={guide.example} />
        )}
      </div>
      <div className="guide-panes">
        <div className="guide-question">
          <h3>{t.self}</h3>
          <p>{content.question}</p>
          <div role="group" aria-label={content.question}>
            {content.choices.map((item, i) => (
              <button key={item} aria-pressed={i === choice} onClick={() => choose(i)}>
                {item}
              </button>
            ))}
          </div>
          <p role="status">{choice !== undefined && content.explanation}</p>
        </div>
        <div className="guide-summary">
          <h3>{t.summary}</h3>
          <p>{content.summary}</p>
        </div>
      </div>
    </section>
  );
}
