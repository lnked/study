import { panelText } from "../i18n/panel";
import { useState } from "react";
import { Bookmark, NotebookPen } from "lucide-react";
import { placeLink, same, type Note, type Place, type Profile, type Save } from "./model";
import { glossary } from "../i18n/glossary";
import { useReadingLocale, ReadingLanguage } from "../i18n/ReadingLanguage";
function Editor({ note, save, close }: { note: Note; save: Save; close: () => void }) {
  const [text, set] = useState(note.text);
  const [busy, block] = useState(false);
  return (
    <form
      onSubmit={async (e) => {
        e.preventDefault();
        block(true);
        if (text.trim() && (await save("note", { ...note, text: text.trim() }))) close();
        else block(false);
      }}
    >
      <fieldset disabled={busy}>
        <legend>
          {panelText("Шаг")} {note.step + 1}
        </legend>
        <textarea
          aria-label={panelText("Текст заметки")}
          placeholder={panelText("Что важно запомнить?")}
          maxLength={4000}
          value={text}
          onChange={(e) => set(e.target.value)}
        />
        <div className="student-row">
          <button className="primary" disabled={!text.trim()}>
            {panelText("Сохранить заметку")}
          </button>
          <button type="button" onClick={close}>
            {panelText("Отмена")}
          </button>
        </div>
      </fieldset>
    </form>
  );
}
export function Mark({ place, profile, save }: { place: Place; profile: Profile; save: Save }) {
  const [editing, edit] = useState<Place>();
  const marked = profile.bookmarks.some((b) => same(b, place));
  return (
    <div className="study-mark">
      <div className="student-row">
        <button
          aria-pressed={marked}
          onClick={() => save("bookmark", { ...place, enabled: !marked })}
        >
          <Bookmark size={17} fill={marked ? "currentColor" : "none"} />
          {marked ? panelText("Убрать закладку") : panelText("В закладки")}
        </button>
        <button disabled={!!editing} onClick={() => edit(place)}>
          <NotebookPen size={17} />
          {panelText("Заметка к шагу")} {place.step + 1}
        </button>
      </div>
      {editing && (
        <Editor note={{ ...editing, id: 0, text: "" }} close={() => edit(undefined)} save={save} />
      )}
    </div>
  );
}
export function Library({
  profile,
  save,
  title,
}: {
  profile: Profile;
  save: Save;
  title: (id: string) => string;
}) {
  const [locale, choose] = useReadingLocale();
  const terms = glossary(locale);
  const [tab, set] = useState(panelText("Закладки")),
    [query, search] = useState(""),
    [edit, select] = useState<number>();
  const matches = (s: string) => s.toLowerCase().includes(query.trim().toLowerCase());
  const items =
    tab === panelText("Словарь")
      ? terms
          .filter((pair) => matches(pair.join(" ")))
          .map(([term, text]) => (
            <article key={term} lang={locale}>
              <strong>{term}</strong>
              <p>{text}</p>
            </article>
          ))
      : (tab === panelText("Закладки") ? profile.bookmarks : profile.notes)
          .filter((item) => matches(title(item.lessonId) + " " + ("text" in item ? item.text : "")))
          .map((item) => {
            const note = "text" in item ? (item as Note) : undefined;
            return (
              <article key={note ? "n" + note.id : placeLink(item)}>
                <a href={placeLink(item)}>
                  {title(item.lessonId)} {panelText("· Шаг")} {item.step + 1}
                </a>
                {note ? (
                  edit === note.id ? (
                    <Editor note={note} save={save} close={() => select(undefined)} />
                  ) : (
                    <>
                      <p className="note-text">{note.text}</p>
                      <div className="student-row">
                        <button onClick={() => select(note.id)}>{panelText("Изменить")}</button>
                        <button
                          onClick={() => {
                            if (window.confirm(panelText("Удалить заметку?")))
                              void save("delete", { id: note.id });
                          }}
                        >
                          {panelText("Удалить")}
                        </button>
                      </div>
                    </>
                  )
                ) : (
                  <button onClick={() => save("bookmark", { ...item, enabled: false })}>
                    {panelText("Убрать закладку")}
                  </button>
                )}
              </article>
            );
          });
  return (
    <>
      <div className="student-row">
        {[panelText("Закладки"), panelText("Заметки"), panelText("Словарь")].map((t) => (
          <button
            key={t}
            aria-pressed={t === tab}
            onClick={() => {
              set(t);
              search("");
              select(undefined);
            }}
          >
            {t}
          </button>
        ))}
      </div>
      {tab === panelText("Словарь") && (
        <ReadingLanguage label={panelText("Язык словаря")} locale={locale} choose={choose} />
      )}
      <input
        type="search"
        aria-label={panelText("Поиск в библиотеке")}
        placeholder={panelText("Поиск в библиотеке")}
        value={query}
        onChange={(e) => search(e.target.value)}
      />
      {items.length ? (
        items
      ) : (
        <p>
          {query
            ? panelText("Ничего не найдено.")
            : panelText("Сохраните нужный шаг разбора в уроке. Он появится здесь.")}
        </p>
      )}
    </>
  );
}
