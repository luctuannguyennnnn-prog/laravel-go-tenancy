package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"github.com/martinshaw/laravel-go-tenancy"
	"github.com/martinshaw/laravel-go-tenancy/models"
)

type ticket struct {
	ID      int64
	Subject string
	Body    string
	Status  string
}

type orgTicket struct {
	TenantID string
	ticket
}

func centralNav() string {
	return `<nav>
  <a href="/">Helpdesk</a>
  <a href="/tenants">Organizations</a>
  <a href="/tickets">All tickets</a>
</nav>`
}

func tenantNav(org string) string {
	return fmt.Sprintf(`<nav>
  <a href="/">%s inbox</a>
  <a href="/tickets">Tickets</a>
  <a href="http://%s/">Marketing site</a>
</nav>`, esc(org), attr(centralHost))
}

func centralHome(r *web.Request) *web.Response {
	acme := "http://acme." + apex + ".test/"
	beta := "http://beta." + apex + ".test/"
	body := centralNav() + `
<h1>Support desk for every customer org</h1>
<p>Each organization gets its own hostname, database, and ticket inbox.
The marketing site stays on the central host; ticket rows live in tenant
databases. Central can still <em>operate</em> on them by initializing each
tenant with <code>pkg.Run</code>.</p>
<div class="stats">
  <div class="stat"><strong>2</strong><span>Seeded orgs</span></div>
  <div class="stat"><strong>Isolated</strong><span>SQLite per tenant</span></div>
</div>
<div class="card">
  <h3>Try the seeded workspaces</h3>
  <ul class="plain">
    <li><a href="` + attr(acme) + `">acme.` + esc(apex) + `.test</a> — password + billing tickets</li>
    <li><a href="` + attr(beta) + `">beta.` + esc(apex) + `.test</a> — webhooks + export tickets</li>
  </ul>
</div>
<div class="card">
  <h3>Provision a new organization</h3>
  <p>Creates a tenant row on the <strong>central</strong> database, provisions a
  tenant SQLite file, and seeds a welcome ticket. Then open the org subdomain.</p>
  <form method="post" action="/signup">
    <label>Organization id
      <input name="id" placeholder="acme" required pattern="[a-z][a-z0-9-]{1,31}" title="lowercase id">
    </label>
    <button type="submit">Create organization</button>
  </form>
</div>
<p class="meta"><a href="/tenants">Organizations</a> · <a href="/tickets">Close tickets across orgs →</a></p>`
	return page(r, "Helpdesk — central", body)
}

func centralTenants(r *web.Request) *web.Response {
	ctx := tenancy.Central(r)
	tenants, err := model.Query[models.Tenant]().OrderBy("id").Get(ctx)
	if err != nil {
		return web.Fail(err)
	}
	var items strings.Builder
	if len(tenants) == 0 {
		items.WriteString(`<p>No organizations yet. <a href="/">Sign one up</a>.</p>`)
	} else {
		items.WriteString(`<ul class="plain">`)
		for _, t := range tenants {
			host := t.ID + "." + apex + ".test"
			items.WriteString(`<li class="card"><h3>`)
			items.WriteString(esc(t.ID))
			items.WriteString(`</h3><p class="meta">Inbox: <a href="http://`)
			items.WriteString(attr(host))
			items.WriteString(`/">`)
			items.WriteString(esc(host))
			items.WriteString(`</a></p></li>`)
		}
		items.WriteString(`</ul>`)
	}
	body := centralNav() + `<h1>Organizations</h1>
<p>These rows live in the <strong>central</strong> database (queried via
<code>tenancy.Central</code>). Ticket tables stay in each tenant SQLite file.</p>` + items.String()
	return page(r, "Organizations — Helpdesk", body)
}

func centralSignup(pkg *tenancy.Package) web.Handler {
	return func(r *web.Request) *web.Response {
		id, err := normalizeOrgID(r.FormValue("id"))
		if err != nil {
			return page(r, "Signup failed", centralNav()+flashError(err.Error())+`<p><a href="/">Back</a></p>`)
		}
		exists, err := model.Query[models.Tenant]().WhereEq("id", id).Exists(tenancy.Central(r))
		if err != nil {
			return web.Fail(err)
		}
		if exists {
			return page(r, "Signup failed", centralNav()+flashError("organization already exists")+`<p><a href="/">Back</a></p>`)
		}

		tenant := models.Tenant{ID: id}
		if err := pkg.CreateTenant(r, &tenant); err != nil {
			return web.Fail(err)
		}
		if err := model.Update(tenancy.Central(r), &tenant, db.Values{"domain": id}); err != nil {
			return web.Fail(err)
		}
		if err := pkg.Run(r, tenant, func(ctx context.Context) error {
			_, err := db.Exec(ctx,
				`insert into tickets (subject, body, status, created_at, updated_at)
				 values (?, ?, 'open', datetime('now'), datetime('now'))`,
				"Welcome to "+id,
				"Your isolated helpdesk database is ready. Create tickets on this hostname only.",
			)
			return err
		}); err != nil {
			return web.Fail(err)
		}
		_ = pkg.EnsureHerdAlias(r, id+"."+apex)

		inbox := "http://" + id + "." + apex + ".test/"
		body := centralNav() + `<h1>Organization created</h1>
<div class="card">
  <h3>` + esc(id) + `</h3>
  <p>Open the tenant inbox (Herd alias when active):</p>
  <p><a class="btn" href="` + attr(inbox) + `">` + esc(inbox) + `</a></p>
</div>
<p class="meta"><a href="/tenants">View all organizations</a> · <a href="/tickets">All tickets</a></p>`
		return page(r, "Created "+id, body)
	}
}

func loadAllOrgTickets(ctx context.Context, pkg *tenancy.Package) ([]orgTicket, error) {
	tenants, err := model.Query[models.Tenant]().OrderBy("id").Get(tenancy.Central(ctx))
	if err != nil {
		return nil, err
	}
	var all []orgTicket
	for _, tenant := range tenants {
		err := pkg.Run(ctx, tenant, func(tctx context.Context) error {
			rows, err := db.Select[ticket](tctx, `select id, subject, body, status from tickets order by id desc`)
			if err != nil {
				return err
			}
			for _, tk := range rows {
				all = append(all, orgTicket{TenantID: tenant.ID, ticket: tk})
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return all, nil
}

func centralTickets(pkg *tenancy.Package) web.Handler {
	return func(r *web.Request) *web.Response {
		all, err := loadAllOrgTickets(r, pkg)
		if err != nil {
			return web.Fail(err)
		}
		var list strings.Builder
		if len(all) == 0 {
			list.WriteString(`<p>No tickets in any tenant database yet.</p>`)
		}
		for _, tk := range all {
			badge := "badge"
			if tk.Status == "closed" {
				badge = "badge closed"
			}
			inbox := "http://" + tk.TenantID + "." + apex + ".test/tickets/" + strconv.FormatInt(tk.ID, 10)
			list.WriteString(`<div class="card"><h3>`)
			list.WriteString(esc(tk.Subject))
			list.WriteString(` <span class="`)
			list.WriteString(badge)
			list.WriteString(`">`)
			list.WriteString(esc(tk.Status))
			list.WriteString(`</span></h3><p class="meta">org <code>`)
			list.WriteString(esc(tk.TenantID))
			list.WriteString(`</code> · ticket #`)
			list.WriteString(strconv.FormatInt(tk.ID, 10))
			list.WriteString(` · <a href="`)
			list.WriteString(attr(inbox))
			list.WriteString(`">open on tenant host</a></p>`)
			if tk.Status != "closed" {
				list.WriteString(`<div class="row-actions"><form class="inline" method="post" action="/tickets/close">`)
				list.WriteString(`<input type="hidden" name="tenant" value="`)
				list.WriteString(attr(tk.TenantID))
				list.WriteString(`"><input type="hidden" name="id" value="`)
				list.WriteString(strconv.FormatInt(tk.ID, 10))
				list.WriteString(`"><button type="submit" class="secondary">Close in tenant DB</button></form></div>`)
			}
			list.WriteString(`</div>`)
		}
		body := centralNav() + `<h1>All tickets</h1>
<p>Central does not store tickets. This page lists each org’s rows by running
<code>pkg.Run</code> against every tenant database, and can close an open ticket
there.</p>` + list.String()
		return page(r, "All tickets — Helpdesk", body)
	}
}

func centralCloseTicket(pkg *tenancy.Package) web.Handler {
	return func(r *web.Request) *web.Response {
		tenantID, err := normalizeOrgID(r.FormValue("tenant"))
		if err != nil {
			return page(r, "Close failed", centralNav()+flashError(err.Error())+`<p><a href="/tickets">Back</a></p>`)
		}
		id, err := strconv.ParseInt(r.FormValue("id"), 10, 64)
		if err != nil || id < 1 {
			return page(r, "Close failed", centralNav()+flashError("invalid ticket id")+`<p><a href="/tickets">Back</a></p>`)
		}
		tenant, err := model.Query[models.Tenant]().WhereEq("id", tenantID).First(tenancy.Central(r))
		if err != nil {
			if db.IsNotFound(err) {
				return page(r, "Close failed", centralNav()+flashError("unknown organization")+`<p><a href="/tickets">Back</a></p>`)
			}
			return web.Fail(err)
		}
		if err := pkg.Run(r, tenant, func(ctx context.Context) error {
			res, err := db.Exec(ctx,
				`update tickets set status = 'closed', updated_at = datetime('now') where id = ? and status != 'closed'`,
				id,
			)
			if err != nil {
				return err
			}
			n, _ := res.RowsAffected()
			if n == 0 {
				return fmt.Errorf("ticket #%d not found or already closed in %s", id, tenantID)
			}
			return nil
		}); err != nil {
			return page(r, "Close failed", centralNav()+flashError(err.Error())+`<p><a href="/tickets">Back</a></p>`)
		}
		return web.Redirect("/tickets")
	}
}

func tenantDashboard(r *web.Request) *web.Response {
	t, _ := tenancy.TenantFrom(r)
	type counts struct {
		Open   int64
		Closed int64
		Total  int64
	}
	c, err := db.SelectOne[counts](r, `
		select
			sum(case when status = 'open' then 1 else 0 end) as open,
			sum(case when status = 'closed' then 1 else 0 end) as closed,
			count(*) as total
		from tickets`)
	if err != nil {
		return web.Fail(err)
	}
	body := tenantNav(t.ID) + fmt.Sprintf(`
<h1>%s support inbox</h1>
<p>You are on the <strong>tenant</strong> database for <code>%s</code>.
Tickets for other orgs are not visible here — each subdomain has its own pool.</p>
<div class="stats">
  <div class="stat"><strong>%d</strong><span>Open</span></div>
  <div class="stat"><strong>%d</strong><span>Closed</span></div>
  <div class="stat"><strong>%d</strong><span>Total</span></div>
</div>
<p><a class="btn" href="/tickets">View tickets</a></p>`,
		esc(t.ID), esc(t.ID), c.Open, c.Closed, c.Total)
	return page(r, t.ID+" — Helpdesk", body)
}

func tenantTickets(r *web.Request) *web.Response {
	t, _ := tenancy.TenantFrom(r)
	tickets, err := db.Select[ticket](r, `select id, subject, body, status from tickets order by id desc`)
	if err != nil {
		return web.Fail(err)
	}
	var list strings.Builder
	if len(tickets) == 0 {
		list.WriteString(`<p>No tickets yet.</p>`)
	}
	for _, tk := range tickets {
		badge := "badge"
		if tk.Status == "closed" {
			badge = "badge closed"
		}
		list.WriteString(`<div class="card"><h3><a href="/tickets/`)
		list.WriteString(strconv.FormatInt(tk.ID, 10))
		list.WriteString(`">`)
		list.WriteString(esc(tk.Subject))
		list.WriteString(`</a> <span class="`)
		list.WriteString(badge)
		list.WriteString(`">`)
		list.WriteString(esc(tk.Status))
		list.WriteString(`</span></h3><p class="meta">#`)
		list.WriteString(strconv.FormatInt(tk.ID, 10))
		list.WriteString(`</p></div>`)
	}
	body := tenantNav(t.ID) + `<h1>Tickets</h1>` + list.String() + `
<div class="card">
  <h3>New ticket</h3>
  <form method="post" action="/tickets">
    <label>Subject <input name="subject" required maxlength="200"></label>
    <label>Details <textarea name="body" required></textarea></label>
    <button type="submit">Open ticket</button>
  </form>
</div>`
	return page(r, t.ID+" tickets — Helpdesk", body)
}

func tenantCreateTicket(r *web.Request) *web.Response {
	subject := strings.TrimSpace(r.FormValue("subject"))
	body := strings.TrimSpace(r.FormValue("body"))
	if subject == "" || body == "" {
		return page(r, "Invalid ticket", tenantNav("org")+flashError("subject and body are required")+`<p><a href="/tickets">Back</a></p>`)
	}
	res, err := db.Exec(r,
		`insert into tickets (subject, body, status, created_at, updated_at)
		 values (?, ?, 'open', datetime('now'), datetime('now'))`,
		subject, body,
	)
	if err != nil {
		return web.Fail(err)
	}
	id, _ := res.LastInsertId()
	return web.Redirect(fmt.Sprintf("/tickets/%d", id))
}

func tenantShowTicket(r *web.Request) *web.Response {
	t, _ := tenancy.TenantFrom(r)
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(404)
	}
	tk, err := db.SelectOne[ticket](r, `select id, subject, body, status from tickets where id = ?`, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}
	badge := "badge"
	if tk.Status == "closed" {
		badge = "badge closed"
	}
	actions := ""
	if tk.Status != "closed" {
		actions = fmt.Sprintf(`<div class="row-actions">
<form class="inline" method="post" action="/tickets/%d/close"><button type="submit" class="secondary">Close ticket</button></form>
</div>`, tk.ID)
	}
	body := tenantNav(t.ID) + fmt.Sprintf(`
<p class="meta"><a href="/tickets">← Tickets</a></p>
<h1>%s <span class="%s">%s</span></h1>
<p class="meta">Ticket #%d · org <code>%s</code></p>
<div class="card"><p>%s</p></div>%s`,
		esc(tk.Subject), badge, esc(tk.Status), tk.ID, esc(t.ID), esc(tk.Body), actions)
	return page(r, tk.Subject+" — Helpdesk", body)
}

func tenantCloseTicket(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(404)
	}
	res, err := db.Exec(r,
		`update tickets set status = 'closed', updated_at = datetime('now') where id = ?`,
		id,
	)
	if err != nil {
		return web.Fail(err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return web.Abort(404)
	}
	return web.Redirect(fmt.Sprintf("/tickets/%d", id))
}
