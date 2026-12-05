package main

import (
	"fmt"
	"html"
	"strings"

	"go.laravel.com/web"
)

func page(r *web.Request, title, body string) *web.Response {
	var b strings.Builder
	b.WriteString("<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\">")
	b.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">")
	b.WriteString("<title>")
	b.WriteString(html.EscapeString(title))
	b.WriteString("</title><style>")
	b.WriteString(baseCSS)
	b.WriteString("</style></head><body><main class=\"wrap\">")
	b.WriteString(body)
	b.WriteString("</main>")
	b.WriteString(debugDialog(r))
	b.WriteString("</body></html>")
	return web.HTML(b.String())
}

func esc(s string) string { return html.EscapeString(s) }

func attr(s string) string { return html.EscapeString(s) }

func flashError(msg string) string {
	if msg == "" {
		return ""
	}
	return fmt.Sprintf(`<p class="err">%s</p>`, esc(msg))
}

const baseCSS = `
:root { color-scheme: light; --ink:#1a1a18; --muted:#5c5c56; --line:#e4e3df; --bg:#fafaf8; --accent:#0f766e; }
* { box-sizing: border-box; }
body { margin:0; font:16px/1.5 ui-sans-serif,system-ui,sans-serif; color:var(--ink); background:var(--bg); }
.wrap { max-width:42rem; margin:0 auto; padding:2rem 1.25rem 3rem; }
h1 { font-size:1.75rem; font-weight:650; letter-spacing:-0.02em; margin:0 0 .75rem; }
h2 { font-size:1.15rem; margin:1.75rem 0 .6rem; }
p, li { color:var(--muted); }
a { color:var(--accent); }
nav { display:flex; flex-wrap:wrap; gap:.75rem 1.25rem; margin:0 0 1.5rem; padding-bottom:.85rem; border-bottom:1px solid var(--line); }
nav a { text-decoration:none; font-weight:600; color:var(--ink); }
nav a:hover { color:var(--accent); }
.card { border:1px solid var(--line); background:#fff; border-radius:4px; padding:1rem 1.1rem; margin:0 0 .75rem; }
.card h3 { margin:0 0 .35rem; font-size:1rem; }
.meta { font-size:.85rem; color:var(--muted); }
.badge { display:inline-block; font-size:.75rem; font-weight:650; text-transform:uppercase; letter-spacing:.04em; padding:.15rem .45rem; border-radius:2px; background:#ecfdf5; color:#0f766e; }
.badge.closed { background:#f4f4f2; color:#5c5c56; }
form { display:grid; gap:.75rem; margin:1rem 0; }
form.inline { display:inline; margin:0; }
label { display:grid; gap:.3rem; font-weight:600; font-size:.9rem; }
input, textarea { font:inherit; padding:.55rem .65rem; border:1px solid var(--line); border-radius:3px; background:#fff; }
textarea { min-height:6rem; resize:vertical; }
button, .btn { display:inline-flex; align-items:center; justify-content:center; font:inherit; font-weight:650; padding:.55rem .9rem; border:0; border-radius:3px; background:var(--ink); color:#fff; cursor:pointer; text-decoration:none; }
button:hover, .btn:hover { background:#000; }
button.secondary { background:#fff; color:var(--ink); border:1px solid var(--line); }
button.secondary:hover { background:#f4f4f2; }
.err { color:#b91c1c; background:#fef2f2; border:1px solid #fecaca; padding:.65rem .8rem; border-radius:3px; }
.stats { display:flex; gap:1rem; flex-wrap:wrap; margin:1rem 0 1.5rem; }
.stat { flex:1; min-width:7rem; border:1px solid var(--line); background:#fff; border-radius:4px; padding:.85rem 1rem; }
.stat strong { display:block; font-size:1.5rem; letter-spacing:-0.03em; }
.stat span { font-size:.8rem; color:var(--muted); text-transform:uppercase; letter-spacing:.05em; }
ul.plain { list-style:none; padding:0; margin:0; }
ul.plain li { margin:0 0 .5rem; }
.row-actions { display:flex; flex-wrap:wrap; gap:.5rem; align-items:center; margin-top:.55rem; }
.dbg-open { position:fixed; right:1rem; bottom:1rem; z-index:20; font:600 12px/1 ui-sans-serif,system-ui,sans-serif; letter-spacing:.06em; text-transform:uppercase; padding:.55rem .7rem; border:1px solid var(--line); border-radius:3px; background:#fff; color:var(--muted); cursor:pointer; box-shadow:0 1px 2px rgba(0,0,0,.04); }
.dbg-open:hover { color:var(--ink); background:#fff; }
.dbg { position:relative; border:1px solid var(--line); border-radius:6px; padding:1rem 1.1rem 1.25rem; max-width:min(52rem, calc(100vw - 2rem)); width:52rem; background:#fff; color:var(--ink); }
.dbg::backdrop { background:rgba(26,26,24,.35); }
.dbg h2 { margin:.2rem 1.5rem .4rem 0; font-size:1rem; }
.dbg .dbg-x { position:absolute; top:.55rem; right:.55rem; padding:.2rem .45rem; background:transparent; color:var(--muted); border:0; font-size:1.1rem; line-height:1; }
.dbg details { margin:.75rem 0 0; }
.dbg summary { cursor:pointer; font-weight:650; font-size:.9rem; }
.dbg-scroll { overflow:auto; max-height:14rem; margin-top:.45rem; border:1px solid var(--line); }
.dbg table { border-collapse:collapse; font-size:.75rem; width:100%; }
.dbg th, .dbg td { border-bottom:1px solid var(--line); padding:.3rem .45rem; text-align:left; white-space:nowrap; vertical-align:top; }
.dbg th { background:#f4f4f2; position:sticky; top:0; }
`
