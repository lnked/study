// Run against a static build or an explicitly selected pilot, without a browser or session.
import assert from "node:assert/strict";

const [target, publicOrigin] = process.argv.slice(2);
assert(target, "Pass the site URL, followed by its canonical HTTPS origin for an indexable build");
const base = new URL(target).origin;
const origin = publicOrigin ? new URL(publicOrigin).origin : "https://study.example";
assert(origin.startsWith("https://"));

async function get(path, status = 200) {
  const response = await fetch(new URL(path, base), {
    redirect: "manual",
    signal: AbortSignal.timeout(10000),
  });
  assert.equal(response.status, status, path);
  return response;
}

function tags(html, tag, attr, value) {
  return [...html.matchAll(new RegExp("<" + tag + "\\b[^>]*>", "gi"))]
    .map(([text]) =>
      Object.fromEntries(
        [...text.matchAll(/([\w:-]+)=["']([^"']*)["']/g)].map(([, key, v]) => [key, v]),
      ),
    )
    .filter((attrs) => attrs[attr] === value);
}

function unique(values, label) {
  assert.equal(values.length, 1, label);
  assert(values[0]?.trim(), label);
  return values[0];
}

const pages = ["/", "/lesson/"];
const seen = new Set();
for (const path of pages) {
  const html = await (await get(path)).text();
  const meta = (name) =>
    unique(
      tags(html, "meta", name.startsWith("og:") ? "property" : "name", name).map(
        (tag) => tag.content,
      ),
      name,
    );
  for (const field of ["title", "h1"]) {
    const value = unique(
      [...html.matchAll(new RegExp("<" + field + "\\b[^>]*>(.*?)</" + field + ">", "gis"))].map(
        ([, v]) => v.replace(/<[^>]*>/g, "").trim(),
      ),
      field,
    );
    assert(!seen.has(field + value), field);
    seen.add(field + value);
  }
  const description = meta("description");
  assert(!seen.has(description), "description");
  seen.add(description);
  const url = origin + path;
  assert.equal(
    unique(
      tags(html, "link", "rel", "canonical").map((tag) => tag.href),
      "canonical",
    ),
    url,
  );
  assert.equal(meta("og:url"), url);
  assert.equal(meta("og:image"), origin + "/og/" + (path === "/" ? "course" : "lesson") + ".png");
  for (const name of ["title", "description", "type", "site_name", "locale", "image:alt"])
    meta("og:" + name);
  assert.equal(meta("twitter:card"), "summary_large_image");
  assert.equal(/noindex/i.test(meta("robots")), !publicOrigin);
  assert(tags(html, "a", "href", path === "/" ? "/lesson/" : "/").length > 0, "public navigation");
  console.log("OK", path);
}
for (const name of ["course", "lesson", "default"]) {
  const response = await get("/og/" + name + ".png");
  assert.match(response.headers.get("content-type") ?? "", /^image\/png/);
  const img = Buffer.from(await response.arrayBuffer());
  assert.equal(img.toString("hex", 0, 8), "89504e470d0a1a0a");
  assert.equal(img.readUInt32BE(16), 1200);
  assert.equal(img.readUInt32BE(20), 630);
}
assert(
  tags(await (await get("/login/")).text(), "meta", "name", "robots").some((tag) =>
    tag.content.includes("noindex"),
  ),
);
await get("/missing-study-page", 404);
const robots = await (await get("/robots.txt")).text();
assert.equal(/^Disallow:\s*\/\s*$/im.test(robots), !publicOrigin);
if (publicOrigin) assert(robots.includes(origin + "/sitemap.xml"));
const xml = await (await get("/sitemap.xml")).text();
assert.match(xml, /<urlset\b/);
assert.deepEqual(
  [...xml.matchAll(/<loc>(.*?)<\/loc>/g)].map(([, v]) => v).sort(),
  publicOrigin ? pages.map((path) => origin + path) : [],
);
console.log("OK images, login, 404, crawl policy", base);
