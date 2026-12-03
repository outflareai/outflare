package connectorwatch

import (
	"context"
	"encoding/base64"
	"io"
	"log/slog"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/outflareai/outflare/engine/internal/alerts"
	"github.com/outflareai/outflare/engine/internal/connectors"
	"github.com/outflareai/outflare/engine/internal/db"
	"github.com/outflareai/outflare/engine/internal/secrets"
)

// fakeCRM is a connection whose Test answers what the test sets.
type fakeCRM struct {
	mu    sync.Mutex
	err   error
	tests int
}

func (f *fakeCRM) Definition() connectors.Definition {
	return connectors.Definition{ID: "fake_crm", Name: "Fake CRM", Category: connectors.CategoryCRM, Auth: connectors.AuthAPIKey, Status: connectors.Available,
		Fields: []connectors.Field{{Name: "api_key", Label: "API key", Secret: true}}}
}

func (f *fakeCRM) Test(context.Context, *connectors.Client, connectors.Creds) (connectors.Account, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.tests++
	return connectors.Account{Name: "Acme"}, f.err
}

func (f *fakeCRM) set(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = err
}

func (f *fakeCRM) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.tests
}

// fakeAds is an ad connection: adsync tells its failures, so the watcher
// leaves it alone.
type fakeAds struct{ fakeCRM }

func (f *fakeAds) Definition() connectors.Definition {
	return connectors.Definition{ID: "fake_ads", Name: "Fake Ads", Category: connectors.CategoryAds, Auth: connectors.AuthAPIKey, Status: connectors.Available,
		Fields: []connectors.Field{{Name: "api_key", Label: "API key", Secret: true}}, Capabilities: []string{connectors.CapAdsRead}}
}

func (f *fakeAds) AdAccounts(context.Context, *connectors.Client, connectors.Creds) ([]connectors.AdAccount, error) {
	return nil, nil
}

func (f *fakeAds) AdCampaigns(context.Context, *connectors.Client, connectors.Creds, connectors.AdAccount) ([]connectors.AdCampaign, error) {
	return nil, nil
}

func (f *fakeAds) AdDays(context.Context, *connectors.Client, connectors.Creds, connectors.AdAccount, string, string) ([]connectors.AdDay, error) {
	return nil, nil
}

type env struct {
	pool  *pgxpool.Pool
	store *connectors.Store
	w     *Watcher
	crm   *fakeCRM
	ads   *fakeAds
	ws    string
}

func setup(t *testing.T) *env {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := db.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE workspaces, jobs, audit_events CASCADE`); err != nil {
		t.Fatal(err)
	}
	box, err := secrets.NewBox(base64.StdEncoding.EncodeToString(make([]byte, 32)))
	if err != nil {
		t.Fatal(err)
	}
	e := &env{pool: pool, crm: &fakeCRM{}, ads: &fakeAds{}}
	e.store = &connectors.Store{Pool: pool, Box: box, Registry: connectors.NewRegistry([]connectors.Connector{e.crm, e.ads}, nil), Client: &connectors.Client{}}
	e.w = &Watcher{Pool: pool, Store: e.store, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `INSERT INTO workspaces (name, slug) VALUES ('Acme', 'acme') RETURNING id::text`).Scan(&e.ws); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO brands (workspace_id, name, handle) VALUES ($1, 'Acme', 'acme')`, e.ws)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func (e *env) connect(t *testing.T, connector string) string {
	t.Helper()
	var id string
	err := pgx.BeginFunc(context.Background(), e.pool, func(tx pgx.Tx) error {
		i, err := e.store.Insert(context.Background(), tx, e.ws, connector, connectors.AuthAPIKey, "Acme "+connector,
			connectors.Creds{"api_key": "k"}, connectors.Account{Email: "ana@acme.example"}, "")
		id = i.ID
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func (e *env) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := e.pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

// state is a connection's status and when its run of failures began.
func (e *env) state(t *testing.T, id string) (string, *time.Time) {
	t.Helper()
	var status string
	var since *time.Time
	if err := e.pool.QueryRow(context.Background(), `SELECT status, error_since FROM integrations WHERE id = $1`, id).Scan(&status, &since); err != nil {
		t.Fatal(err)
	}
	return status, since
}

func (e *env) alerts(t *testing.T, id string) []string {
	t.Helper()
	rows, err := e.pool.Query(context.Background(), `SELECT dedupe_key FROM alerts WHERE kind = $1 AND target_id = $2 ORDER BY created_at, dedupe_key`, AlertFailing, id)
	if err != nil {
		t.Fatal(err)
	}
	keys, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return keys
}

// fail records a refused sign-in the way any caller does, through Checked.
func (e *env) fail(t *testing.T, id string) {
	t.Helper()
	if err := e.store.Checked(context.Background(), e.pool, e.ws, id, nil, connectors.Errf(connectors.ErrAuth, "the key was refused")); err != nil {
		t.Fatal(err)
	}
}

// The migration adds error_since; Checked sets it when a connection breaks,
// keeps it while it stays broken, and clears it when it works.
func TestErrorSince(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	var indexed bool
	if err := e.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_indexes WHERE indexname = 'integrations_error_since_idx')`).Scan(&indexed); err != nil || !indexed {
		t.Fatalf("index: %v %v", indexed, err)
	}
	id := e.connect(t, "fake_crm")
	if status, since := e.state(t, id); status != connectors.StatusConnected || since != nil {
		t.Fatalf("new: %s %v", status, since)
	}
	e.fail(t, id)
	status, first := e.state(t, id)
	if status != connectors.StatusError || first == nil {
		t.Fatalf("refused: %s %v", status, first)
	}
	e.fail(t, id)
	if _, since := e.state(t, id); since == nil || !since.Equal(*first) {
		t.Fatalf("still refused moved the start: %v, want %v", since, first)
	}
	// An outage says nothing about the key: as before, it is no failure.
	if err := e.store.Checked(ctx, e.pool, e.ws, id, nil, connectors.Errf(connectors.ErrUnavailable, "timeout")); err != nil {
		t.Fatal(err)
	}
	if status, since := e.state(t, id); status != connectors.StatusConnected || since != nil {
		t.Fatalf("outage: %s %v", status, since)
	}
	e.fail(t, id)
	if err := e.store.Checked(ctx, e.pool, e.ws, id, &connectors.Account{Name: "Acme"}, nil); err != nil {
		t.Fatal(err)
	}
	if status, since := e.state(t, id); status != connectors.StatusConnected || since != nil {
		t.Fatalf("works: %s %v", status, since)
	}
}

// Nobody hears before the connection has failed for FailingAfter; after,
// they hear once, however many passes run.
func TestThresholdAndDedupe(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	id := e.connect(t, "fake_crm")
	e.fail(t, id)
	e.exec(t, `UPDATE integrations SET error_since = now() - interval '30 minutes' WHERE id = $1`, id)
	checked, raised, err := e.w.Once(ctx)
	if err != nil || checked != 0 || raised != 0 {
		t.Fatalf("too soon: checked %d raised %d %v", checked, raised, err)
	}
	if keys := e.alerts(t, id); len(keys) != 0 {
		t.Fatalf("alerted too soon: %v", keys)
	}

	e.exec(t, `UPDATE integrations SET error_since = now() - interval '2 hours' WHERE id = $1`, id)
	if _, raised, err := e.w.Once(ctx); err != nil || raised != 1 {
		t.Fatalf("due: raised %d %v", raised, err)
	}
	for range 3 {
		if _, raised, err := e.w.Once(ctx); err != nil || raised != 0 {
			t.Fatalf("again: raised %d %v", raised, err)
		}
	}
	keys := e.alerts(t, id)
	if len(keys) != 1 {
		t.Fatalf("alerts %v, want one", keys)
	}
	if e.crm.count() != 0 {
		t.Fatalf("checked a connection checked within the last six hours %d times", e.crm.count())
	}
	r, err := alerts.Load(ctx, e.pool, e.ws, firstAlert(t, e, id))
	if err != nil {
		t.Fatal(err)
	}
	if v := alerts.Describe(ctx, e.pool, r); v.Title != "Acme fake_crm stopped working" || v.Path != "connectors/fake_crm" {
		t.Fatalf("view %+v", v)
	}
	if r.Data["connector"] != "fake_crm" || r.BrandID == nil {
		t.Fatalf("alert %+v", r)
	}
}

func firstAlert(t *testing.T, e *env, id string) string {
	t.Helper()
	var a string
	if err := e.pool.QueryRow(context.Background(), `SELECT id::text FROM alerts WHERE kind = $1 AND target_id = $2 ORDER BY created_at LIMIT 1`, AlertFailing, id).Scan(&a); err != nil {
		t.Fatal(err)
	}
	return a
}

// A failing connection is checked again after RecheckEvery: one that works
// is connected again without an alert, and if it breaks later that is a
// new run, told again.
func TestRecheckRecovers(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	id := e.connect(t, "fake_crm")
	e.fail(t, id)
	e.exec(t, `UPDATE integrations SET error_since = now() - interval '2 hours', last_checked_at = now() - interval '7 hours' WHERE id = $1`, id)
	checked, raised, err := e.w.Once(ctx)
	if err != nil || checked != 1 || raised != 0 || e.crm.count() != 1 {
		t.Fatalf("recheck: checked %d raised %d tests %d %v", checked, raised, e.crm.count(), err)
	}
	if status, since := e.state(t, id); status != connectors.StatusConnected || since != nil {
		t.Fatalf("after a working check: %s %v", status, since)
	}

	// It breaks again, is told, works again, and breaks a third time: two
	// runs past the threshold, two alerts.
	e.fail(t, id)
	e.exec(t, `UPDATE integrations SET error_since = now() - interval '3 hours' WHERE id = $1`, id)
	if _, raised, err := e.w.Once(ctx); err != nil || raised != 1 {
		t.Fatalf("second run: raised %d %v", raised, err)
	}
	e.exec(t, `UPDATE integrations SET last_checked_at = now() - interval '7 hours' WHERE id = $1`, id)
	if _, _, err := e.w.Once(ctx); err != nil {
		t.Fatal(err)
	}
	e.fail(t, id)
	e.exec(t, `UPDATE integrations SET error_since = now() - interval '90 minutes' WHERE id = $1`, id)
	if _, raised, err := e.w.Once(ctx); err != nil || raised != 1 {
		t.Fatalf("third run: raised %d %v", raised, err)
	}
	if keys := e.alerts(t, id); len(keys) != 2 || keys[0] == keys[1] {
		t.Fatalf("alerts %v, want two runs", keys)
	}
}

// A recheck the provider still refuses keeps the run's start; one that
// can't reach the provider leaves the connection failing as it was.
func TestRecheckStillFailing(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	id := e.connect(t, "fake_crm")
	e.fail(t, id)
	e.exec(t, `UPDATE integrations SET error_since = now() - interval '20 minutes', last_checked_at = now() - interval '7 hours' WHERE id = $1`, id)
	_, start := e.state(t, id)

	e.crm.set(connectors.Errf(connectors.ErrAuth, "the key was refused"))
	if checked, raised, err := e.w.Once(ctx); err != nil || checked != 1 || raised != 0 {
		t.Fatalf("refused: checked %d raised %d %v", checked, raised, err)
	}
	if status, since := e.state(t, id); status != connectors.StatusError || since == nil || !since.Equal(*start) {
		t.Fatalf("refused: %s %v, want error since %v", status, since, start)
	}

	e.crm.set(connectors.Errf(connectors.ErrUnavailable, "timeout"))
	e.exec(t, `UPDATE integrations SET last_checked_at = now() - interval '7 hours' WHERE id = $1`, id)
	if checked, _, err := e.w.Once(ctx); err != nil || checked != 1 {
		t.Fatalf("outage: checked %d %v", checked, err)
	}
	var lastError string
	var recent bool
	if err := e.pool.QueryRow(ctx, `SELECT last_error, last_checked_at > now() - interval '1 minute' FROM integrations WHERE id = $1`, id).Scan(&lastError, &recent); err != nil {
		t.Fatal(err)
	}
	if status, since := e.state(t, id); status != connectors.StatusError || since == nil || !since.Equal(*start) || lastError != "the key was refused" || !recent {
		t.Fatalf("outage: %s %v %q %v", status, since, lastError, recent)
	}
	if e.crm.count() != 2 {
		t.Fatalf("tests %d", e.crm.count())
	}
}

// Ad connections are adsync's to tell (ads.sync_failed).
func TestSkipsAdConnections(t *testing.T) {
	e := setup(t)
	id := e.connect(t, "fake_ads")
	e.fail(t, id)
	e.exec(t, `UPDATE integrations SET error_since = now() - interval '2 days', last_checked_at = now() - interval '2 days' WHERE id = $1`, id)
	if checked, raised, err := e.w.Once(context.Background()); err != nil || checked != 0 || raised != 0 || e.ads.count() != 0 {
		t.Fatalf("checked %d raised %d tests %d %v", checked, raised, e.ads.count(), err)
	}
}
