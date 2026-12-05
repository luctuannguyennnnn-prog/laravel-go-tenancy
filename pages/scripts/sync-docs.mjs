#!/usr/bin/env node
/**
 * Copy repo docs/*.md into src/content/docs for the static site build.
 * Keeps pages/ as a thin presentation layer over the canonical markdown.
 */
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const root = path.resolve(__dirname, "../..");
const srcDocs = path.join(root, "docs");
// Keep outside src/content so Astro does not treat these as collections.
const destDocs = path.resolve(__dirname, "../doc-source");

fs.rmSync(destDocs, { recursive: true, force: true });
fs.mkdirSync(destDocs, { recursive: true });

const files = fs
  .readdirSync(srcDocs)
  .filter((name) => name.endsWith(".md"))
  .sort();

for (const name of files) {
  const raw = fs.readFileSync(path.join(srcDocs, name), "utf8");
  const rewritten = rewriteDocLinks(raw);
  fs.writeFileSync(path.join(destDocs, name), rewritten);
}

const index = {
  generatedAt: new Date().toISOString(),
  files: files.map((name) => {
    const slug = name.replace(/\.md$/, "");
    const title = titleFromMarkdown(
      fs.readFileSync(path.join(destDocs, name), "utf8"),
      slug,
    );
    return { slug, title, file: name };
  }),
};

fs.writeFileSync(
  path.join(destDocs, "index.json"),
  JSON.stringify(index, null, 2) + "\n",
);

console.log(`Synced ${files.length} docs → doc-source`);

function titleFromMarkdown(md, fallback) {
  const match = md.match(/^#\s+(.+)$/m);
  return match ? match[1].trim() : fallback;
}

/** Point in-docs relative .md links at /docs/<slug>/ site routes. */
function rewriteDocLinks(md) {
  return md.replace(
    /\[([^\]]+)\]\((?!https?:|\/|#|mailto:)([^)]+\.md)(#[^)]*)?\)/g,
    (_, label, href, hash = "") => {
      const slug = href.replace(/^\.\//, "").replace(/\.md$/, "");
      return `[${label}](../${slug}/${hash})`;
    },
  );
}
