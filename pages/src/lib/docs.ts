import fs from "node:fs";
import path from "node:path";
import { marked, type Tokens } from "marked";
import { gfmHeadingId } from "marked-gfm-heading-id";
import GithubSlugger from "github-slugger";
import { createHighlighter, type Highlighter } from "shiki";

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
    title: "Getting Started",
    slugs: ["introduction", "getting-started", "how-it-works", "configuration"],
  },
  {
    title: "Tenancy",
    slugs: [
      "identification",
      "tenants-and-domains",
      "multi-database",
      "single-database",
      "bootstrappers",
    ],
  },
  {
    title: "Security",
    slugs: ["security"],
  },
  {
    title: "Digging Deeper",
    slugs: ["commands", "events", "herd", "testing", "examples"],
  },
];

const LANG_ALIASES: Record<string, string> = {
  golang: "go",
  shell: "bash",
  sh: "bash",
  zsh: "bash",
  console: "bash",
};

const SUPPORTED_LANGS = ["go", "bash", "text", "json", "yaml", "toml"] as const;

let highlighter: Highlighter | null = null;
let markedReady: Promise<void> | null = null;

function resolveLang(raw: string | undefined, code: string): string {
  const alias = (raw || "").trim().toLowerCase();
  if (alias) {
    const mapped = LANG_ALIASES[alias] ?? alias;
    if ((SUPPORTED_LANGS as readonly string[]).includes(mapped)) return mapped;
    return "text";
  }
  // Bare fences in these docs are almost always Go.
  if (/^\s*(package |func |type |import |return |tenancy\.|pkg\.|route\.)/m.test(code)) {
    return "go";
  }
  if (/^\s*(\$ |go |laravel |curl |npm |export )/m.test(code)) {
    return "bash";
  }
  return "text";
}

function escapeFallback(code: string) {
  return code
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;");
}

async function ensureMarked() {
  if (!markedReady) {
    markedReady = (async () => {
      highlighter = await createHighlighter({
        themes: ["github-dark-dimmed"],
        langs: [...SUPPORTED_LANGS],
      });

      marked.use(gfmHeadingId());
      marked.use({
        renderer: {
          code({ text, lang }: Tokens.Code) {
            const resolved = resolveLang(lang, text);
            try {
              return highlighter!.codeToHtml(text, {
                lang: resolved,
                theme: "github-dark-dimmed",
                tabindex: false,
              });
            } catch {
              return `<pre class="shiki"><code>${escapeFallback(text)}</code></pre>`;
            }
          },
        },
      });
    })();
  }
  await markedReady;
}

export function listDocs(): DocMeta[] {
  const indexPath = path.join(docsDir, "index.json");
  if (!fs.existsSync(indexPath)) {
    throw new Error("docs index missing; run npm run prebuild / sync-docs first");
  }
  const index = JSON.parse(fs.readFileSync(indexPath, "utf8")) as {
    files: DocMeta[];
  };
  return index.files;
}

export async function getDoc(
  slug: string,
): Promise<{ meta: DocMeta; html: string; headings: { id: string; text: string; depth: number }[] } | null> {
  const meta = listDocs().find((d) => d.slug === slug);
  if (!meta) return null;
  await ensureMarked();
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
