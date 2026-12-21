import { readFile } from "node:fs/promises";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";
import { publication } from "./seo";
import { localeOf, pagePath, pages } from "./src/routes";

export default defineConfig(({ mode, command }) => {
  const site = publication(
    process.env.STUDY_PUBLIC_ORIGIN,
    process.env.STUDY_INDEXABLE,
    command === "build" && mode === "production",
    command === "serve",
  );
  return {
    appType: "mpa",
    define: { __STUDY_PREVIEW__: JSON.stringify(command === "serve") },
    plugins: [
      react(),
      {
        name: "study-pages",
        transformIndexHtml: {
          order: "pre",
          handler(html, context) {
            const path = pagePath(context.path);
            return path ? site.render(html, path, localeOf(context.path)) : html;
          },
        },
        generateBundle() {
          this.emitFile({ type: "asset", fileName: "robots.txt", source: site.robots });
          this.emitFile({ type: "asset", fileName: "sitemap.xml", source: site.sitemap });
        },
        configureServer(server) {
          server.middlewares.use(async (req, res, next) => {
            const path = req.url?.split("?")[0];
            // Preview routes exist only in the dev server, never in the build inputs.
            if (
              path &&
              (req.method === "GET" || req.method === "HEAD") &&
              localeOf(path) !== "ru"
            ) {
              try {
                const template = await readFile(
                  import.meta.dirname + pagePath(path) + "index.html",
                  "utf8",
                );
                const html = await server.transformIndexHtml(path, template);
                res.setHeader("Content-Type", "text/html; charset=utf-8");
                res.setHeader("Cache-Control", "no-store");
                res.end(html);
              } catch (error) {
                next(error);
              }
            } else if (path === "/robots.txt") {
              res.setHeader("Content-Type", "text/plain; charset=utf-8");
              res.end(site.robots);
            } else if (path === "/sitemap.xml") {
              res.setHeader("Content-Type", "application/xml; charset=utf-8");
              res.end(site.sitemap);
            } else next();
          });
        },
      },
    ],
    server: {
      host: "127.0.0.1",
      port: 5191,
      strictPort: true,
      fs: { allow: [import.meta.dirname, `${import.meta.dirname}/../node_modules`] },
      proxy: { "/api": "http://127.0.0.1:8091" },
    },
    build: {
      write: mode !== "check",
      rolldownOptions: { input: pages.map((path) => import.meta.dirname + path + "index.html") },
    },
  };
});
