import { renderToStaticMarkup, renderToString } from "react-dom/server";
import { LoginPending, PublicPage } from "./src/PublicPage";
import { pageURL, pages, locales, type Locale, type Page } from "./src/routes";
import { copy } from "./src/i18n";

const ogLocales = {
  ru: "ru_RU",
  en: "en_US",
  es: "es_ES",
  "pt-BR": "pt_BR",
  de: "de_DE",
  fr: "fr_FR",
  "zh-CN": "zh_CN",
};
function details(page: Page, locale: Locale) {
  const t = copy(locale);
  if (page === "/")
    return {
      title: t.courseMeta,
      description: t.courseDescription,
      cover: "course",
      alt: locale === "ru" ? "study — курс Go с нуля" : t.courseMeta,
    };
  if (page === "/lesson/")
    return {
      title: t.lessonMeta,
      description: t.lessonDescription,
      cover: "lesson",
      alt: locale === "ru" ? "study — первая программа на Go" : t.lessonMeta,
    };
  return {
    cover: "default",
    title: "Вход в study",
    description: "Войдите по коду из письма, чтобы продолжить обучение и сохранять свой прогресс.",
    alt: "study — интерактивный учебник Go",
  };
}
export function publication(
  domain: string | undefined,
  flag: string | undefined,
  production: boolean,
  preview = false,
) {
  const origin = domain || "https://study.example";
  // A DNS name only. Do not accept credentials, paths, query strings or fragments.
  if (
    !/^https:\/\/(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}$/.test(origin) ||
    new URL(origin).origin !== origin
  ) {
    throw new Error("STUDY_PUBLIC_ORIGIN must be an HTTPS origin such as https://study.example");
  }
  const enabled =
    production && flag === "true" && !/\.(example|test|localhost|invalid)$/.test(origin);
  const indexed = pages.filter((path) => enabled && path !== "/login/");
  const robots = enabled
    ? `User-agent: *\nDisallow: /api/\nSitemap: ${origin}/sitemap.xml\n`
    : "User-agent: *\nDisallow: /\n";
  const sitemap = `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
${indexed.map((path) => `  <url><loc>${origin}${path}</loc></url>`).join("\n")}
</urlset>\n`;

  function render(html: string, page: Page, locale: Locale = "ru") {
    if (locale !== "ru" && (!preview || production || page === "/login/"))
      throw new Error("Unpublished locale");
    const { title, description, alt, cover } = details(page, locale);
    const lesson = page === "/lesson/";
    const url = origin + (page === "/login/" ? page : pageURL(locale, lesson));
    const image = origin + "/og/" + (locale === "ru" ? cover : locale + "-" + cover) + ".png";
    const alternatives = preview && !production ? locales : (["ru"] as const);
    const head = renderToStaticMarkup(
      <>
        <title>{title}</title>
        <meta name="description" content={description} />
        <meta
          name="robots"
          content={indexed.includes(page) ? "index, follow" : "noindex, nofollow"}
        />
        <link rel="canonical" href={url} />
        {preview && <link rel="stylesheet" href="/src/i18n/locales.css" />}
        {page !== "/login/" && (
          <>
            {alternatives.map((value) => (
              <link
                key={value}
                rel="alternate"
                hrefLang={value}
                href={origin + pageURL(value, lesson)}
              />
            ))}
            <link rel="alternate" hrefLang="x-default" href={origin + page} />
          </>
        )}
        <meta property="og:title" content={title} />
        <meta property="og:description" content={description} />
        <meta property="og:type" content={page === "/lesson/" ? "article" : "website"} />
        <meta property="og:url" content={url} />
        <meta property="og:site_name" content="study" />
        <meta property="og:locale" content={ogLocales[locale]} />
        <meta property="og:image" content={image} />
        <meta property="og:image:alt" content={alt} />
        <meta property="og:image:width" content="1200" />
        <meta property="og:image:height" content="630" />
        <meta name="twitter:card" content="summary_large_image" />
        <meta name="twitter:title" content={title} />
        <meta name="twitter:description" content={description} />
        <meta name="twitter:image" content={image} />
        <meta name="twitter:image:alt" content={alt} />
      </>,
    );
    const content = renderToString(
      page === "/login/" ? (
        <LoginPending />
      ) : (
        <PublicPage
          lesson={lesson}
          locale={locale}
          preview={preview}
          signedIn={false}
          state={{ status: "loading" }}
          retry={() => {}}
        />
      ),
    );
    return html
      .replace('lang="ru"', 'lang="' + locale + '"')
      .replace("<!--metadata-->", () => head)
      .replace("<!--content-->", () => content);
  }
  return { render, robots, sitemap };
}
