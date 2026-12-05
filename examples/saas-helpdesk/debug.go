package main

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"github.com/martinshaw/laravel-go-tenancy"
)

type namedTable struct {
	Name string
	HTML string
}

func debugDialog(r *web.Request) string {
	label := "central"
	ctx := tenancy.Central(r)
	if t, ok := tenancy.TenantFrom(r); ok {
		label = "tenant " + t.ID
		ctx = r
	}

	tables, err := dumpTables(ctx)
	if err != nil {
		return fmt.Sprintf(`<dialog class="dbg" open><p class="err">debug dump: %s</p></dialog>`, esc(err.Error()))
	}

	var b strings.Builder
	b.WriteString(`<dialog class="dbg" id="db-debug">`)
	b.WriteString(`<form method="dialog"><button class="dbg-x" value="cancel" aria-label="Close">×</button></form>`)
	b.WriteString(`<h2>DB debug · `)
	b.WriteString(esc(label))
	b.WriteString(`</h2>`)
	b.WriteString(`<p class="meta">Live rows on the connection for this request (central via <code>tenancy.Central</code>, or the identified tenant pool).</p>`)
	if len(tables) == 0 {
		b.WriteString(`<p class="meta">No user tables.</p>`)
	}
	for _, t := range tables {
		b.WriteString(`<details open><summary>`)
		b.WriteString(esc(t.Name))
		b.WriteString(`</summary>`)
		b.WriteString(t.HTML)
		b.WriteString(`</details>`)
	}
	b.WriteString(`</dialog>`)
	b.WriteString(`<button type="button" class="dbg-open" onclick="document.getElementById('db-debug').showModal()">DB</button>`)
	return b.String()
}

func dumpTables(ctx context.Context) ([]namedTable, error) {
	names, err := db.Select[struct{ Name string }](ctx,
		`select name from sqlite_master where type = 'table' and name not like 'sqlite_%' order by name`)
	if err != nil {
		return nil, err
	}
	out := make([]namedTable, 0, len(names))
	for _, n := range names {
		html, err := dumpTable(ctx, n.Name)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", n.Name, err)
		}
		out = append(out, namedTable{Name: n.Name, HTML: html})
	}
	return out, nil
}

func dumpTable(ctx context.Context, name string) (string, error) {
	// Demo-only introspection against SQLite; table names come from sqlite_master.
	rows, err := db.From(ctx).QueryContext(ctx, "select * from "+quoteIdent(name)+" limit 50")
	if err != nil {
		return "", err
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return "", err
	}
	if len(cols) == 0 {
		return `<p class="meta">empty schema</p>`, nil
	}

	var b strings.Builder
	b.WriteString(`<div class="dbg-scroll"><table><thead><tr>`)
	for _, c := range cols {
		b.WriteString(`<th>`)
		b.WriteString(esc(c))
		b.WriteString(`</th>`)
	}
	b.WriteString(`</tr></thead><tbody>`)

	raw := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	count := 0
	for rows.Next() {
		for i := range raw {
			ptrs[i] = &raw[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return "", err
		}
		b.WriteString(`<tr>`)
		for _, v := range raw {
			b.WriteString(`<td>`)
			b.WriteString(esc(fmt.Sprint(cellValue(v))))
			b.WriteString(`</td>`)
		}
		b.WriteString(`</tr>`)
		count++
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	if count == 0 {
		b.WriteString(`<tr><td colspan="`)
		b.WriteString(fmt.Sprintf("%d", len(cols)))
		b.WriteString(`" class="meta">no rows</td></tr>`)
	}
	b.WriteString(`</tbody></table></div>`)
	return b.String(), nil
}

func quoteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func cellValue(v any) any {
	switch x := v.(type) {
	case []byte:
		return string(x)
	case nil:
		return "∅"
	default:
		return x
	}
}
