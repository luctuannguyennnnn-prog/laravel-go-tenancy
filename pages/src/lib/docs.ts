import fs from "node:fs";
import path from "node:path";
import { marked } from "marked";
import { gfmHeadingId } from "marked-gfm-heading-id";
import GithubSlugger from "github-slugger";

// Resolve from package cwd (pages/) so this works in both Vite/Astro source
// and the compiled dist bundle during static generation.
const docsDir = path.resolve(process.cwd(), "doc-source");

export type DocMeta = {
  slug: string;
  title: string;
  file: string;
};

export type DocNavGroup = {
  title: string;
  items: DocMeta[];
};

const navOrder: { title: string; slugs: string[] }[] = [
  {
    title: "Start here",
    slugs: ["introduction", "getting-started", "how-it-works"],
  },
  {
    title: "Core",
    slugs: [
      "identification",
      "tenants-and-domains",
      "multi-database",
      "single-database",
      "bootstrappers",
      "security",
    ],
  },
  {
    title: "Operate",
    slugs: ["configuration", "commands", "events", "herd", "testing", "examples"],
  },
];

marked.use(gfmHeadingId());

export function listDocs(): DocMeta[] {
  const indexPath = path.join(docsDir, "index.json");
  if (!fs.existsSync(indexPath)) {
    throw new Error("docs index missing — run npm run prebuild / sync-docs first");
  }
  const index = JSON.parse(fs.readFileSync(indexPath, "utf8")) as {
    files: DocMeta[];
  };
  return index.files;
}

export function getDoc(slug: string): { meta: DocMeta; html: string; headings: { id: string; text: string; depth: number }[] } | null {
  const meta = listDocs().find((d) => d.slug === slug);
  if (!meta) return null;
  const md = fs.readFileSync(path.join(docsDir, meta.file), "utf8");
  const headings = extractHeadings(md);
  const html = marked.parse(md, { async: false }) as string;
  return { meta, html, headings };
}

export function navGroups(): DocNavGroup[] {
  const docs = listDocs();
  const bySlug = new Map(docs.map((d) => [d.slug, d]));
  const used = new Set<string>();
  const groups: DocNavGroup[] = navOrder.map((group) => {
    const items = group.slugs
      .map((slug) => bySlug.get(slug))
      .filter((d): d is DocMeta => Boolean(d));
    items.forEach((d) => used.add(d.slug));
    return { title: group.title, items };
  });
  const rest = docs.filter((d) => !used.has(d.slug));
  if (rest.length) {
    groups.push({ title: "More", items: rest });
  }
  return groups.filter((g) => g.items.length > 0);
}

function extractHeadings(md: string) {
  const slugger = new GithubSlugger();
  const headings: { id: string; text: string; depth: number }[] = [];
  for (const line of md.split("\n")) {
    const match = /^(#{2,3})\s+(.+)$/.exec(line);
    if (!match) continue;
    const depth = match[1].length;
    const text = match[2].replace(/<[^>]+>/g, "").trim();
    headings.push({ id: slugger.slug(text), text, depth });
  }
  return headings;
}
