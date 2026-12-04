import { readFileSync, writeFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import ui from "@nuxt/ui/vite";
import vue from "@vitejs/plugin-vue";
import { defineConfig, loadEnv, type Plugin } from "vite";

const rootDir = dirname(fileURLToPath(import.meta.url));

function siteUrlFromEnv(mode: string): string {
  const env = loadEnv(mode, rootDir, "");
  return (env.VITE_SITE_URL || "http://localhost:5173").replace(/\/$/, "");
}

// YYYY-MM-DD of this build; fills <lastmod> in sitemap.xml.
const buildDate = new Date().toISOString().slice(0, 10);

function replaceSiteUrl(text: string, siteUrl: string): string {
  return text.replaceAll("__SITE_URL__", siteUrl).replaceAll("__BUILD_DATE__", buildDate);
}

function siteUrlPlugin(siteUrl: string): Plugin {
  const seoFiles = ["robots.txt", "sitemap.xml"] as const;
  const publicDir = resolve(rootDir, "public");
  let outDir = resolve(rootDir, "dist");

  return {
    name: "howfast-site-url",
    configResolved(config) {
      // Honor --outDir / build.outDir instead of assuming "dist".
      outDir = resolve(config.root, config.build.outDir);
    },
    transformIndexHtml(html) {
      return replaceSiteUrl(html, siteUrl);
    },
    configureServer(server) {
      for (const name of seoFiles) {
        server.middlewares.use(`/${name}`, (_req, res) => {
          const body = replaceSiteUrl(readFileSync(resolve(publicDir, name), "utf8"), siteUrl);
          res.setHeader(
            "Content-Type",
            name.endsWith(".xml") ? "application/xml; charset=utf-8" : "text/plain; charset=utf-8",
          );
          res.end(body);
        });
      }
    },
    closeBundle() {
      for (const name of seoFiles) {
        const src = readFileSync(resolve(publicDir, name), "utf8");
        writeFileSync(resolve(outDir, name), replaceSiteUrl(src, siteUrl));
      }
    },
  };
}

export default defineConfig(({ mode }) => {
  const siteUrl = siteUrlFromEnv(mode);

  return {
    plugins: [vue(), ui({ colorMode: false }), siteUrlPlugin(siteUrl)],
    worker: {
      format: "es",
    },
    server: {
      port: 5173,
    },
  };
});