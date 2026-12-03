// Package connectorwatch tells a brand when one of its connections stops
// working. A connection goes to error when its provider refuses the
// stored sign-in or key (connectors.Store.Checked); nothing that reads
// it works until someone connects it again, and nobody hears unless they
// open Connectors. Every hour a worker checks each failing connection
// again, at most every six hours, the same way the Test button does, and
// puts it back to connected when it works again. A connection still
// failing an hour after it started raises the connector.failing alert,
// once per run of failures: the alert's key is the connection and when
// the run began (integrations.error_since).
//
// Ad connections are left out: their sync raises ads.sync_failed for the
// same thing (package adsync).
package connectorwatch

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/outflareai/outflare/engine/internal/alerts"
	"github.com/outflareai/outflare/engine/internal/auth"
	"github.com/outflareai/outflare/engine/internal/connectors"
	"github.com/outflareai/outflare/engine/internal/jobs"
	"github.com/outflareai/outflare/engine/internal/track"
)

// AlertFailing is the alert for a connection that keeps failing.
const AlertFailing = "connector.failing"

const (
	// FailingAfter is how long a connection fails before its brand hears.
	// A recheck in between that works puts it back without an alert.
	FailingAfter = time.Hour
	// RecheckEvery is how often a failing connection is checked again.
	RecheckEvery = 6 * time.Hour
	// batch is how many connections one pass checks again, and how many
	// alerts it raises.
	batch = 50
)

func init() {
	alerts.Register(alerts.Kind{ID: AlertFailing, Title: "Connection failing",
		Description: "A connection's provider refused its sign-in or key for an hour or more, so what reads it (syncs, sends, reports) has stopped. Once each time it starts failing; Outflare checks it again every six hours and puts it back when it works. It goes to the owners and admins.",
		Scope:       auth.ScopeIntegrationsRead, Describe: describeFailing})
}

// connectionBrand is the one brand a connection serves: its own, a
// workspace connection shared with one brand, or the workspace's first.
const connectionBrand = `COALESCE(i.brand_id, CASE WHEN cardinality(i.brand_ids) = 1 THEN i.brand_ids[1] END,
	outflare_first_brand(i.workspace_id))`

// Watcher checks failing connections again and raises the alert.
type Watcher struct {
	Pool  *pgxpool.Pool
	Store *connectors.Store
	Log   *slog.Logger
}

// Run checks every interval until ctx ends.
func (w *Watcher) Run(ctx context.Context, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		if _, _, err := w.Once(ctx); err != nil && ctx.Err() == nil {
			track.Fail(ctx, w.Log, track.Event{Name: "integration.watch_failed", ActorType: "system", Surface: "system"}, "internal", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Once checks the failing connections that are due again, then raises the
// alert for those still failing past FailingAfter. It returns how many it
// checked and how many alerts it raised (a repeat of one already raised
// counts too: alerts.Raise folds it). Only one worker runs it at a time.
func (w *Watcher) Once(ctx context.Context) (checked, raised int, err error) {
	conn, err := w.Pool.Acquire(ctx)
	if err != nil {
		return 0, 0, err
	}
	defer conn.Release()
	var locked bool
	if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock(hashtextextended('connector_watch', 0))`).Scan(&locked); err != nil {
		return 0, 0, err
	}
	if !locked {
		return 0, 0, nil // another worker has it
	}
	defer conn.Exec(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock(hashtextextended('connector_watch', 0))`)

	skip := w.adConnectors()
	if checked, err = w.recheck(ctx, skip); err != nil {
		return checked, 0, err
	}
	raised, err = w.raise(ctx, skip)
	return checked, raised, err
}

// adConnectors are the connectors whose failures adsync already tells.
func (w *Watcher) adConnectors() []string {
	out := []string{}
	if w.Store == nil || w.Store.Registry == nil {
		return out
	}
	for _, d := range w.Store.Registry.All() {
		if c, ok := w.Store.Registry.Get(d.ID); ok {
			if _, ads := c.(connectors.AdsReader); ads {
				out = append(out, d.ID)
			}
		}
	}
	return out
}

type failing struct {
	id, ws, connector string
	since             *time.Time
	lastError         *string
}

// recheck tests the failing connections not checked for RecheckEvery,
// oldest first. A connection that works is connected again; one the
// provider still refuses stays failing; one that couldn't be reached is
// left failing and tried again RecheckEvery later, since an outage says
// nothing about whether the sign-in works.
func (w *Watcher) recheck(ctx context.Context, skip []string) (int, error) {
	rows, err := w.Pool.Query(ctx, `SELECT id::text, workspace_id::text, connector, error_since, last_error FROM integrations
		WHERE status = 'error' AND connector <> ALL($1) AND (last_checked_at IS NULL OR last_checked_at < now() - make_interval(secs => $2))
		ORDER BY last_checked_at NULLS FIRST, id LIMIT $3`, skip, RecheckEvery.Seconds(), batch)
	if err != nil {
		return 0, err
	}
	var list []failing
	var f failing
	if _, err := pgx.ForEachRow(rows, []any{&f.id, &f.ws, &f.connector, &f.since, &f.lastError}, func() error {
		list = append(list, f)
		return nil
	}); err != nil {
		return 0, err
	}
	done := 0
	for _, f := range list {
		if ctx.Err() != nil {
			return done, ctx.Err()
		}
		result, err := w.check(ctx, f)
		if err != nil {
			return done, err
		}
		track.Emit(ctx, track.Event{Name: "integration.rechecked", WorkspaceID: f.ws, ActorType: "system", Surface: "system",
			Props: map[string]any{"integration_id": f.id, "connector": f.connector, "result": result}})
		done++
	}
	return done, nil
}

// check tests one connection again and says how it went: connected,
// failing or unreachable.
func (w *Watcher) check(ctx context.Context, f failing) (string, error) {
	o, err := w.Store.Open(ctx, w.Pool, f.ws, f.id)
	var callErr error
	var acct connectors.Account
	switch {
	case errors.Is(err, connectors.ErrNotFound):
		return "removed", nil
	case err != nil:
		// Open records a refused renewal itself (Checked).
		callErr = err
	default:
		acct, callErr = o.Connector.Test(ctx, o.Client, o.Creds)
		if callErr == nil || connectors.KindOf(callErr) == connectors.ErrAuth {
			if err := w.Store.Checked(ctx, w.Pool, f.ws, f.id, &acct, callErr); err != nil {
				return "", err
			}
		}
	}
	switch {
	case callErr == nil:
		return "connected", nil
	case connectors.KindOf(callErr) == connectors.ErrAuth:
		// Checked renews a refused OAuth sign-in, which may heal it.
		var status string
		if err := w.Pool.QueryRow(ctx, `SELECT status FROM integrations WHERE workspace_id = $1 AND id = $2`, f.ws, f.id).Scan(&status); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return "removed", nil
			}
			return "", err
		}
		if status == connectors.StatusConnected {
			return "connected", nil
		}
		return "failing", nil
	}
	// An outage: Open may have recorded it as connected (as the Test
	// button does). Put the connection back as it was, failing since the
	// same time with the same message, and try again RecheckEvery later.
	if _, err := w.Pool.Exec(ctx, `UPDATE integrations SET status = 'error', error_since = COALESCE($3, now()), last_error = $4,
			last_checked_at = now(), updated_at = now()
		WHERE workspace_id = $1 AND id = $2`, f.ws, f.id, f.since, f.lastError); err != nil {
		return "", err
	}
	return "unreachable", nil
}

// raise raises the alert for each connection failing for FailingAfter or
// more. The key is the connection and when its run of failures began, so
// each run is told once and the next run is told again.
func (w *Watcher) raise(ctx context.Context, skip []string) (int, error) {
	// The key is worked out here once, so the query can leave out the
	// runs already told and a long list is never stuck on them.
	rows, err := w.Pool.Query(ctx, `SELECT id, ws, connector, brand, key, hours FROM (
			SELECT i.id::text AS id, i.workspace_id AS wsid, i.workspace_id::text AS ws, i.connector, `+connectionBrand+`::text AS brand,
				i.id::text || ':' || to_char(i.error_since AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"') AS key,
				floor(extract(epoch FROM now() - i.error_since) / 3600)::int AS hours, i.error_since
			FROM integrations i
			WHERE i.status = 'error' AND i.error_since <= now() - make_interval(secs => $2) AND i.connector <> ALL($1)) f
		WHERE NOT EXISTS (SELECT 1 FROM alerts a WHERE a.workspace_id = f.wsid AND a.kind = $3 AND a.dedupe_key = f.key)
		ORDER BY error_since, id LIMIT $4`, skip, FailingAfter.Seconds(), AlertFailing, batch)
	if err != nil {
		return 0, err
	}
	type due struct {
		id, ws, connector, key string
		brand                  *string
		hours                  int
	}
	var list []due
	var d due
	if _, err := pgx.ForEachRow(rows, []any{&d.id, &d.ws, &d.connector, &d.brand, &d.key, &d.hours}, func() error {
		list = append(list, d)
		return nil
	}); err != nil {
		return 0, err
	}
	n := 0
	for _, d := range list {
		err := pgx.BeginFunc(ctx, w.Pool, func(tx pgx.Tx) error {
			_, err := alerts.Raise(ctx, tx, alerts.Alert{WorkspaceID: d.ws, BrandID: d.brand, Kind: AlertFailing,
				DedupeKey: d.key, TargetType: "integration", TargetID: d.id,
				Data: map[string]any{"connector": d.connector, "hours": d.hours}})
			return err
		})
		if err != nil {
			track.Fail(ctx, w.Log, track.Event{Name: "integration.failing_alert_failed", WorkspaceID: d.ws, ActorType: "system", Surface: "system",
				Props: map[string]any{"integration_id": d.id, "connector": d.connector}}, "internal", err)
			continue
		}
		n++
	}
	return n, nil
}

// describeFailing reads the connection fresh: it may work again by now.
// It never quotes the provider's message, which can carry customer data.
func describeFailing(ctx context.Context, q jobs.Querier, a alerts.Row) (alerts.View, error) {
	var name, connector, status string
	if err := q.QueryRow(ctx, `SELECT name, connector, status FROM integrations WHERE id = $1 AND workspace_id = $2`,
		a.TargetID, a.WorkspaceID).Scan(&name, &connector, &status); err != nil {
		return alerts.View{}, err
	}
	if name == "" {
		name = "A connection"
	}
	v := alerts.View{Path: "connectors/" + connector}
	if status == connectors.StatusConnected {
		v.Title = name + " works again"
		v.Text = "It was failing, and works again now."
		return v, nil
	}
	v.Title = name + " stopped working"
	v.Text = "Its provider keeps refusing the sign-in or key, so what reads it has stopped. Open the connection and connect it again."
	return v, nil
}
