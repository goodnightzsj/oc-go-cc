// Package storage provides SQLite-based persistent storage for the proxy.
package storage

import (
	"context"
	"database/sql"
	"database/sql/driver"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/routatic/proxy/internal/history"
	"github.com/routatic/proxy/internal/site"
	_ "modernc.org/sqlite"
)

type Database struct {
	db   *sql.DB
	path string
	mu   sync.RWMutex

	// analyticsBaseline is the parsed Config.AnalyticsBaseline; zero means the
	// full history is analysed.
	analyticsBaseline time.Time

	// SQLite has one connection; queued aggregates must recheck the cache after
	// the preceding load completes instead of repeating the same cold scan.
	aggregateLoad chan struct{}

	// summaries caches history summaries, keyed by the query that produced
	// them, and is valid only while summaryRevision still matches the table.
	// It lives here rather than on Requests because that type is built per HTTP
	// request and would carry the cache to the grave with it.
	summaryMu       sync.Mutex
	summaries       map[string]*RequestSummary
	summaryRevision string

	// analytics caches the per-window aggregate the dashboard polls for. It is
	// keyed by the resolved window and validated the same way summaries are -
	// by the request table's revision counter, which every committed write
	// advances - so one poll against an unchanged table costs one counter read.
	analyticsMu       sync.Mutex
	analytics         map[string]*AnalyticsSnapshot
	analyticsRevision string
	hourly            map[string][]DailyTokenPoint
	hourlyRevision    string
	tokenSummaries    map[string]*TokenSummary
	tokenSummaryRev   string
	// closedTokenSummaries holds token summaries for windows that end before
	// today's UTC midnight. No request landing today can change those totals,
	// so their entries survive revision bumps for tokenSummaryClosedTTL (see
	// TokenSummary) instead of being cleared with the rest.
	closedTokenSummaries map[string]closedTokenSummary
	// activity holds the per-minute request counts behind the overview's
	// live pulse. It is one small indexed query over the trailing half hour
	// and has its own map for the same reason the hourly trend does: the
	// pulse is polled on the overview while the analytics tab keeps its own
	// snapshot warm.
	activity         map[string][]MinuteActivity
	activityRevision string

	// latency caches the performance panel's answer, validated the same way.
	// latencyAt stamps when each entry was computed: the all-time snapshot is
	// allowed to outlive a revision bump for a short TTL (see Snapshot), and
	// the stamp is what that check reads.
	latencyMu       sync.Mutex
	latencies       map[string]*LatencySnapshot
	latencyRevision string
	latencyAt       map[string]time.Time

	// channels caches the history filter's channel list. It is a GROUP BY over
	// every row with a non-null channel, requested on the same three-second
	// poll as the history page, and it has no filter to make it cheap: without
	// a cache the dashboard re-scanned the whole table every three seconds
	// while a platform was selected.
	channelsMu       sync.Mutex
	channels         map[string][]string
	channelsRevision string
}

// AnalyticsBaseline reports the configured cutoff for analytics aggregates.
// The zero time means no cutoff.
func (d *Database) AnalyticsBaseline() time.Time {
	return d.analyticsBaseline
}

// summaryCacheLimit bounds the cache. The dashboard offers a handful of filter
// combinations, so this is far more room than it needs; the limit exists so a
// script sweeping query parameters cannot grow the map without bound.
const summaryCacheLimit = 32

// cachedSummary returns the summary stored for this filter, if the cache still
// describes the same rows.
//
// The revision is held once for the whole map rather than per entry: a change
// to the table invalidates every filter's answer at the same instant, so there
// is nothing a per-entry copy could express that this cannot.
func (d *Database) cachedSummary(key, revision string) (*RequestSummary, bool) {
	d.summaryMu.Lock()
	defer d.summaryMu.Unlock()
	if d.summaryRevision != revision {
		return nil, false
	}
	summary, ok := d.summaries[key]
	return summary, ok
}

// cachedChannels returns the channel list for one provider scope, if the cache
// still describes the same rows.
func (d *Database) cachedChannels(provider, revision string) ([]string, bool) {
	d.channelsMu.Lock()
	defer d.channelsMu.Unlock()
	if d.channelsRevision != revision {
		return nil, false
	}
	channels, ok := d.channels[provider]
	return channels, ok
}

func (d *Database) storeChannels(provider, revision string, channels []string) {
	d.channelsMu.Lock()
	defer d.channelsMu.Unlock()
	// The key is a query parameter, so the map needs the same ceiling the
	// summary cache has; without it a page sweeping ?provider= grows it without
	// bound, and every miss runs a full-table GROUP BY.
	if d.channelsRevision != revision || len(d.channels) >= summaryCacheLimit {
		d.channels = make(map[string][]string, summaryCacheLimit)
		d.channelsRevision = revision
	}
	d.channels[provider] = channels
}

func (d *Database) storeSummary(key, revision string, summary *RequestSummary) {
	d.summaryMu.Lock()
	defer d.summaryMu.Unlock()
	if d.summaryRevision != revision || len(d.summaries) >= summaryCacheLimit {
		d.summaries = make(map[string]*RequestSummary, summaryCacheLimit)
		d.summaryRevision = revision
	}
	d.summaries[key] = summary
}

type Config struct {
	DatabasePath string `json:"database_path"`
	// RetentionDays bounds how long a request row is kept. Negative disables
	// cleanup; zero uses DefaultRetentionDays.
	//
	// The default is sized by the longest reader of this table: the Quota tab's
	// monthly view sums the current 31-day subscription cycle, so a shorter
	// retention silently reports part of the month as the whole month.
	RetentionDays   int  `json:"retention_days"`
	VacuumOnStartup bool `json:"vacuum_on_startup"`
	WALEnabled      bool `json:"wal_enabled"`
	// AnalyticsBaseline optionally drops requests recorded before this instant
	// from every analytics aggregate, as an RFC3339 timestamp. Use it when an
	// older build recorded a token split that cannot be trusted — for example a
	// prompt billed entirely as fresh input because the upstream cache fields
	// were never parsed. Those rows cannot be recomputed (the hit/miss
	// breakdown was never stored), so excluding them is the only way to make
	// the cost figure match the provider's own billing. Empty means no cutoff.
	AnalyticsBaseline string `json:"analytics_baseline,omitempty"`
}

// DefaultRetentionDays covers the 31-day subscription cycle the Quota tab's
// per-model ledger sums, plus a week of slack for a late-draining window.
const DefaultRetentionDays = 38

var DefaultConfig = Config{
	DatabasePath:    "~/.local/share/routatic-proxy/data.db",
	RetentionDays:   DefaultRetentionDays,
	VacuumOnStartup: false,
	WALEnabled:      true,
}

// Overlay describes storage settings a caller explicitly configured. The zero
// value means "nothing set", so applying it changes nothing.
type Overlay struct {
	DatabasePath      string
	RetentionDays     int
	VacuumOnStartup   bool
	WALEnabled        *bool
	AnalyticsBaseline string
}

// WithOverlay returns cfg with the caller's configured fields applied on top.
//
// Callers must not assemble a Config from scratch out of user input. A config
// file that sets only analytics_baseline would otherwise leave DatabasePath
// empty, and Open is skipped entirely when that is empty — silently disabling
// persistence and every analytics endpoint along with it.
func (c Config) WithOverlay(o Overlay) Config {
	if o.DatabasePath != "" {
		c.DatabasePath = o.DatabasePath
	}
	if o.RetentionDays != 0 {
		c.RetentionDays = o.RetentionDays
	}
	if o.VacuumOnStartup {
		c.VacuumOnStartup = true
	}
	if o.WALEnabled != nil {
		c.WALEnabled = *o.WALEnabled
	}
	if o.AnalyticsBaseline != "" {
		c.AnalyticsBaseline = o.AnalyticsBaseline
	}
	return c
}

func Open(cfg Config) (*Database, error) {
	path := expandPath(cfg.DatabasePath)

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}
	if err := prepareDatabaseFile(path); err != nil {
		return nil, err
	}

	// modernc.org/sqlite only parses the _pragma, _time_format and _txlock DSN
	// parameters. The bare _journal_mode / _synchronous / _busy_timeout form
	// used by mattn/go-sqlite3 is silently ignored here, which left WAL off
	// (journal_mode=delete) and busy_timeout at 0 — every write that hit
	// contention failed immediately with SQLITE_BUSY instead of waiting.
	dsn := path + "?_pragma=busy_timeout(5000)"
	if cfg.WALEnabled {
		dsn += "&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)"
	}

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	// Schema work is fast and must not be starved; the backfills below scan the
	// whole request table and need their own budget. They used to share this
	// one, so a large database spent it on migrations and then failed every
	// backfill with deadline exceeded on each start.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	database := &Database{
		db:            db,
		path:          path,
		aggregateLoad: make(chan struct{}, 1),
	}

	// Parse the baseline here so a malformed timestamp surfaces at startup
	// rather than silently disabling the cutoff on every dashboard request.
	if raw := strings.TrimSpace(cfg.AnalyticsBaseline); raw != "" {
		baseline, parseErr := time.Parse(time.RFC3339, raw)
		if parseErr != nil {
			_ = db.Close()
			return nil, fmt.Errorf("parse analytics_baseline %q: %w", raw, parseErr)
		}
		database.analyticsBaseline = baseline
	}

	if err := database.initSchema(ctx); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("init schema: %w", err)
	}

	// Lightweight column migrations for databases created by older versions.
	if err := database.migrateColumns(ctx); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("migrate request columns: %w", err)
	}
	if err := database.normalizeRequestCreatedAt(ctx); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("normalize request timestamps: %w", err)
	}
	if err := database.initHistoryRevision(ctx); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("init history revision: %w", err)
	}
	if err := database.initSummaryRollup(ctx); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("init summary rollup: %w", err)
	}
	if err := database.clearCatalogAPIKeys(ctx); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("clear persisted catalog API keys: %w", err)
	}

	// Seed default model prices so analytics dashboard shows meaningful
	// cost numbers immediately for new/existing installs. Idempotent.
	_ = database.SeedDefaultModelPrices(ctx)

	backfillCtx, cancelBackfill := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancelBackfill()
	if _, err := database.BackfillRequestCosts(backfillCtx); err != nil {
		slog.Warn("request cost backfill warning", "err", err)
	}
	if n, err := database.BackfillPeakMultipliers(backfillCtx); err != nil {
		slog.Warn("peak multiplier backfill warning", "err", err)
	} else if n > 0 {
		slog.Info("restored peak markers on imported requests", "rows", n)
	}

	if cfg.VacuumOnStartup {
		// Maintenance, not a precondition: a vacuum that cannot finish says
		// nothing about whether the database can serve, and failing startup over
		// it turned a slow disk into an outage.
		vacuumCtx, cancelVacuum := context.WithTimeout(context.Background(), 10*time.Minute)
		if _, err := db.ExecContext(vacuumCtx, "VACUUM"); err != nil {
			slog.Warn("vacuum on startup did not finish; continuing", "err", err)
		}
		cancelVacuum()
	}
	if err := secureDatabaseFiles(path); err != nil {
		_ = database.Close()
		return nil, err
	}

	return database, nil
}

// Persistent triggers cover every writer, including another process or older
// CLI. The revision commits (or rolls back) with its request rows. Install the
// counter and triggers atomically so no writer can slip between them.
//
// Acquire the write reservation before any schema read. A deferred read-to-write
// upgrade can fail immediately under contention instead of using busy_timeout.
func (d *Database) initHistoryRevision(ctx context.Context) error {
	const ddl = `
		CREATE TABLE IF NOT EXISTS history_revision (
			id INTEGER PRIMARY KEY CHECK (id = 1),
			revision INTEGER NOT NULL
		);
		INSERT OR IGNORE INTO history_revision (id, revision) VALUES (1, 0);
		CREATE TRIGGER IF NOT EXISTS requests_revision_insert AFTER INSERT ON requests
		BEGIN UPDATE history_revision SET revision = revision + 1 WHERE id = 1; END;
		CREATE TRIGGER IF NOT EXISTS requests_revision_update AFTER UPDATE ON requests
		BEGIN UPDATE history_revision SET revision = revision + 1 WHERE id = 1; END;
		CREATE TRIGGER IF NOT EXISTS requests_revision_delete AFTER DELETE ON requests
		BEGIN UPDATE history_revision SET revision = revision + 1 WHERE id = 1; END;
	`
	return d.applyHistoryRevision(ctx, ddl)
}

// summaryRollupSchema is the incremental aggregate behind the unfiltered
// history summary: one row per (model, provider, scenario, day) bucket - the
// exact grouping Requests.summarize uses - holding the 11 sums that query
// computes. On a 121k-row production history it is 174 rows, so reading it
// costs nothing next to the 2-3s GROUP BY over every request row it replaces.
//
// It is maintained in Go, not by triggers. A trigger on requests would have to
// reference columns the column-migration tests drop (outcome_known among
// them), and SQLite refuses DROP COLUMN while a trigger names the column. The
// write path is Requests.Insert, which updates the table and the revision
// marker in the same transaction; anything else that writes requests (the
// costs CLI, a reconcile, an old binary) advances history_revision without
// touching the table, and the marker mismatch makes the next summary rebuild
// it once from the request rows. That keeps the rollup a cache of the table,
// never a second source.
const summaryRollupSchema = `
	CREATE TABLE IF NOT EXISTS requests_summary_rollup (
		model TEXT NOT NULL,
		provider TEXT NOT NULL,
		scenario TEXT NOT NULL,
		day TEXT NOT NULL,
		requests INTEGER NOT NULL DEFAULT 0,
		successes INTEGER NOT NULL DEFAULT 0,
		success_rows INTEGER NOT NULL DEFAULT 0,
		input_tokens INTEGER NOT NULL DEFAULT 0,
		output_tokens INTEGER NOT NULL DEFAULT 0,
		cache_read_tokens INTEGER NOT NULL DEFAULT 0,
		cache_creation_tokens INTEGER NOT NULL DEFAULT 0,
		total_tokens INTEGER NOT NULL DEFAULT 0,
		cost_usd REAL NOT NULL DEFAULT 0,
		cost_rows INTEGER NOT NULL DEFAULT 0,
		fallbacks INTEGER NOT NULL DEFAULT 0,
		latency_sum INTEGER NOT NULL DEFAULT 0,
		latency_count INTEGER NOT NULL DEFAULT 0,
		tp_tokens INTEGER NOT NULL DEFAULT 0,
		tp_duration INTEGER NOT NULL DEFAULT 0,
		content_tokens INTEGER NOT NULL DEFAULT 0,
		content_duration INTEGER NOT NULL DEFAULT 0,
		content_samples INTEGER NOT NULL DEFAULT 0,
		generation_tokens INTEGER NOT NULL DEFAULT 0,
		generation_duration INTEGER NOT NULL DEFAULT 0,
		generation_samples INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (model, provider, scenario, day)
	);
`

// summaryRollupColumnMigrations adds the analytics columns to a rollup table
// created by an older build. They hold the per-bucket aggregates the analytics
// snapshot folds (latency, throughput, generation), so the snapshot can read
// whole-day buckets from the rollup instead of scanning every request row.
// Existing rows keep the zero defaults; the marker no longer matches the
// revision, so the first read rebuilds the table with every column filled.
var summaryRollupColumnMigrations = []columnMigration{
	{"requests_summary_rollup", "fallbacks", `ALTER TABLE requests_summary_rollup ADD COLUMN fallbacks INTEGER NOT NULL DEFAULT 0`},
	{"requests_summary_rollup", "latency_sum", `ALTER TABLE requests_summary_rollup ADD COLUMN latency_sum INTEGER NOT NULL DEFAULT 0`},
	{"requests_summary_rollup", "latency_count", `ALTER TABLE requests_summary_rollup ADD COLUMN latency_count INTEGER NOT NULL DEFAULT 0`},
	{"requests_summary_rollup", "tp_tokens", `ALTER TABLE requests_summary_rollup ADD COLUMN tp_tokens INTEGER NOT NULL DEFAULT 0`},
	{"requests_summary_rollup", "tp_duration", `ALTER TABLE requests_summary_rollup ADD COLUMN tp_duration INTEGER NOT NULL DEFAULT 0`},
	{"requests_summary_rollup", "content_tokens", `ALTER TABLE requests_summary_rollup ADD COLUMN content_tokens INTEGER NOT NULL DEFAULT 0`},
	{"requests_summary_rollup", "content_duration", `ALTER TABLE requests_summary_rollup ADD COLUMN content_duration INTEGER NOT NULL DEFAULT 0`},
	{"requests_summary_rollup", "content_samples", `ALTER TABLE requests_summary_rollup ADD COLUMN content_samples INTEGER NOT NULL DEFAULT 0`},
	{"requests_summary_rollup", "generation_tokens", `ALTER TABLE requests_summary_rollup ADD COLUMN generation_tokens INTEGER NOT NULL DEFAULT 0`},
	{"requests_summary_rollup", "generation_duration", `ALTER TABLE requests_summary_rollup ADD COLUMN generation_duration INTEGER NOT NULL DEFAULT 0`},
	{"requests_summary_rollup", "generation_samples", `ALTER TABLE requests_summary_rollup ADD COLUMN generation_samples INTEGER NOT NULL DEFAULT 0`},
}

// summaryRollupMarkerKey names the schema_info row holding the revision the
// rollup table describes.
const summaryRollupMarkerKey = "requests_summary_rollup_revision"

// initSummaryRollup creates the rollup table. It deliberately does not
// backfill here: the first Summary call after open sees the marker missing and
// rebuilds from requests under the aggregate gate, which is also where a
// stale marker after a CLI import is healed. Doing it at open would spend
// startup time on a table nobody may read this session.
func (d *Database) initSummaryRollup(ctx context.Context) error {
	if _, err := d.db.ExecContext(ctx, summaryRollupSchema); err != nil {
		return err
	}
	added, err := d.applyColumnMigrations(ctx, summaryRollupColumnMigrations)
	if err != nil {
		return err
	}
	if added {
		// A rollup table that predates the analytics columns holds zeros in
		// them while its marker may still name the current revision. Clearing
		// the marker makes the next read rebuild the table with every column
		// filled rather than trusting the zero-filled rows.
		if _, err := d.db.ExecContext(ctx, `DELETE FROM schema_info WHERE key = ?`, summaryRollupMarkerKey); err != nil {
			return err
		}
	}
	return nil
}

// rollupMarker reads the revision the rollup table describes.
func (d *Database) rollupMarker(ctx context.Context) (string, bool, error) {
	var value string
	err := d.db.QueryRowContext(ctx, `SELECT value FROM schema_info WHERE key = ?`, summaryRollupMarkerKey).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return value, true, nil
}

func (d *Database) applyHistoryRevision(ctx context.Context, ddl string) error {
	conn, err := d.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	committed := false
	defer func() {
		if committed {
			return
		}
		// Cancellation can race BEGIN or auto-rollback a statement. Preserve
		// the original error and discard the connection regardless of cleanup.
		_, _ = conn.ExecContext(context.Background(), "ROLLBACK")
		_ = conn.Raw(func(any) error { return driver.ErrBadConn })
	}()
	if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return err
	}
	if _, err := conn.ExecContext(ctx, ddl); err != nil {
		return err
	}
	if _, err := conn.ExecContext(ctx, "COMMIT"); err != nil {
		return err
	}
	committed = true
	return nil
}

func prepareDatabaseFile(path string) error {
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0600)
	if err != nil {
		return fmt.Errorf("prepare database file: %w", err)
	}
	if err := file.Chmod(0600); err != nil {
		_ = file.Close()
		return fmt.Errorf("secure database file: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close database file: %w", err)
	}
	return nil
}

func secureDatabaseFiles(path string) error {
	for _, candidate := range []string{path, path + "-wal", path + "-shm"} {
		if err := os.Chmod(candidate, 0600); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("secure database file %q: %w", candidate, err)
		}
	}
	return nil
}

func (d *Database) initSchema(ctx context.Context) error {
	schema := `
	CREATE TABLE IF NOT EXISTS requests (
		id TEXT PRIMARY KEY,
		-- The caller's X-Request-ID. Not unique and not the key: one client id
		-- can cover several attempts, and the row key must stay per execution.
		request_id TEXT,
		model TEXT NOT NULL,
		requested_model TEXT,
		provider TEXT,
		scenario TEXT,
		start_time TIMESTAMP NOT NULL,
		duration_ms INTEGER,
		input_tokens INTEGER,
		output_tokens INTEGER,
		cache_read_tokens INTEGER DEFAULT 0,
		cache_creation_tokens INTEGER DEFAULT 0,
		reasoning_tokens INTEGER DEFAULT 0,
		cost_usd REAL,
		cost_source TEXT,
		details_known INTEGER NOT NULL DEFAULT 1,
		outcome_known INTEGER,
		usage_trusted INTEGER NOT NULL DEFAULT 0,
		streaming INTEGER,
		success INTEGER,
		error_msg TEXT,
		attempt INTEGER DEFAULT 1,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_requests_start_time ON requests(start_time);
	CREATE INDEX IF NOT EXISTS idx_requests_start_instant ON requests(julianday(start_time) DESC, id ASC);
	CREATE INDEX IF NOT EXISTS idx_requests_model ON requests(model);
	CREATE INDEX IF NOT EXISTS idx_requests_created_at ON requests(created_at);

	CREATE TABLE IF NOT EXISTS provider_usage (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		snapshot_at TIMESTAMP NOT NULL,
		observed_at TIMESTAMP NOT NULL,
		provider TEXT,
		plan TEXT,
		model TEXT NOT NULL,
		input_tokens INTEGER NOT NULL DEFAULT 0,
		output_tokens INTEGER NOT NULL DEFAULT 0,
		reasoning_tokens INTEGER NOT NULL DEFAULT 0,
		cache_read_tokens INTEGER NOT NULL DEFAULT 0,
		cache_write_5m_tokens INTEGER NOT NULL DEFAULT 0,
		cache_write_1h_tokens INTEGER NOT NULL DEFAULT 0,
		cost_units INTEGER NOT NULL DEFAULT 0
	);

	CREATE INDEX IF NOT EXISTS idx_provider_usage_observed_at ON provider_usage(observed_at);
	CREATE INDEX IF NOT EXISTS idx_provider_usage_model ON provider_usage(model);


	CREATE TABLE IF NOT EXISTS schema_info (
		key TEXT PRIMARY KEY,
		value TEXT
	);

	INSERT OR IGNORE INTO schema_info (key, value) VALUES ('version', '1');

	CREATE TABLE IF NOT EXISTS providers (
		name TEXT PRIMARY KEY,
		base_url TEXT,
		api_key TEXT,
		enabled INTEGER DEFAULT 1,
		anthropic_tools_disabled INTEGER DEFAULT 0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_providers_enabled ON providers(enabled);

	CREATE TABLE IF NOT EXISTS models (
		id TEXT PRIMARY KEY,
		provider TEXT NOT NULL,
		name TEXT NOT NULL,
		display_name TEXT,
		context_window INTEGER,
		max_output_tokens INTEGER,
		cost_input_per_m REAL,
		cost_output_per_m REAL,
		supports_tools INTEGER DEFAULT 1,
		supports_vision INTEGER DEFAULT 0,
		supports_reasoning INTEGER DEFAULT 0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (provider) REFERENCES providers(name)
	);

	CREATE INDEX IF NOT EXISTS idx_models_provider ON models(provider);
	CREATE INDEX IF NOT EXISTS idx_models_name ON models(name);
	`

	_, err := d.db.ExecContext(ctx, schema)
	return err
}

// columnMigration is one column an older database may be missing.
//
// The table and column are named separately from the DDL so the migration can
// ask SQLite what exists instead of provoking an error and reading its text.
// Matching "duplicate column" in the driver's message worked, but it tied
// startup to a phrase modernc.org/sqlite happens to use today: a release that
// reworded it would make every ADD COLUMN look like a real failure and no
// database would open.
type columnMigration struct {
	table  string
	column string
	ddl    string
}

// migrateColumns adds every column that a database created by an older version
// may be missing. Idempotent: columns already present are skipped by asking the
// table's own schema, and any error from an ADD COLUMN aborts startup rather
// than leaving the schema half-migrated.
func (d *Database) migrateColumns(ctx context.Context) error {
	migrations := []columnMigration{
		{"requests", "attempt", `ALTER TABLE requests ADD COLUMN attempt INTEGER DEFAULT 1`},
		// Existing rows keep NULL: their client id was never recorded, and
		// inventing one would be worse than an honest absence.
		{"requests", "request_id", `ALTER TABLE requests ADD COLUMN request_id TEXT`},
		// Legacy rows retain NULL and their existing attempt-based fallback identity.
		{"requests", "candidate_position", `ALTER TABLE requests ADD COLUMN candidate_position INTEGER CHECK(candidate_position >= 1)`},
		{"requests", "cache_read_tokens", `ALTER TABLE requests ADD COLUMN cache_read_tokens INTEGER DEFAULT 0`},
		{"requests", "cache_creation_tokens", `ALTER TABLE requests ADD COLUMN cache_creation_tokens INTEGER DEFAULT 0`},
		{"requests", "cost_usd", `ALTER TABLE requests ADD COLUMN cost_usd REAL`},
		{"requests", "cost_source", `ALTER TABLE requests ADD COLUMN cost_source TEXT`},
		{"requests", "reasoning_tokens", `ALTER TABLE requests ADD COLUMN reasoning_tokens INTEGER DEFAULT 0`},
		{"requests", "details_known", `ALTER TABLE requests ADD COLUMN details_known INTEGER NOT NULL DEFAULT 1`},
		// NULL preserves legacy writers; observedOutcome resolves their recorded evidence.
		{"requests", "outcome_known", `ALTER TABLE requests ADD COLUMN outcome_known INTEGER`},
		{"requests", "usage_trusted", `ALTER TABLE requests ADD COLUMN usage_trusted INTEGER NOT NULL DEFAULT 0`},
		{"requests", "peak_multiplier", `ALTER TABLE requests ADD COLUMN peak_multiplier REAL NOT NULL DEFAULT 1`},
		// Existing rows keep NULL, meaning "the client asked for the model that
		// served it, or the request predates the column". Both read as no
		// reroute, which is the honest answer for a row that never recorded one.
		{"requests", "requested_model", `ALTER TABLE requests ADD COLUMN requested_model TEXT`},
		// The channel the upstream gateway reported serving the request on.
		// NULL means "this platform does not publish one, or the row predates
		// the column" - not "the channel was empty". Only ClinePass fills it.
		{"requests", "upstream_channel", `ALTER TABLE requests ADD COLUMN upstream_channel TEXT`},
		// Canonical gateway model or the existing differing-model observation.
		{"requests", "upstream_model", `ALTER TABLE requests ADD COLUMN upstream_model TEXT`},
		// A separate source declaration; old rows cannot be inferred or backfilled.
		{"requests", "response_model", `ALTER TABLE requests ADD COLUMN response_model TEXT`},
		{"requests", "key_hint", `ALTER TABLE requests ADD COLUMN key_hint TEXT`},
		// Milliseconds from request start to the upstream's first byte. NULL
		// means it was not measured - a non-streaming request has no first byte,
		// and an attempt that failed before the body opened never had one. Zero
		// is not used for that: it would read as an instant response.
		{"requests", "first_byte_ms", `ALTER TABLE requests ADD COLUMN first_byte_ms INTEGER`},
		// Missing stream milestones stay NULL, including every pre-migration row.
		{"requests", "first_event_ms", `ALTER TABLE requests ADD COLUMN first_event_ms INTEGER`},
		{"requests", "first_content_ms", `ALTER TABLE requests ADD COLUMN first_content_ms INTEGER`},
		{"requests", "message_end_ms", `ALTER TABLE requests ADD COLUMN message_end_ms INTEGER`},
		// One source-stream sample, independent of the legacy output milestones.
		{"requests", "generation_first_output_ms", `ALTER TABLE requests ADD COLUMN generation_first_output_ms INTEGER`},
		{"requests", "generation_duration_ms", `ALTER TABLE requests ADD COLUMN generation_duration_ms INTEGER`},
		{"requests", "generation_output_tokens", `ALTER TABLE requests ADD COLUMN generation_output_tokens INTEGER`},
		// The reasoning level the client asked for, after normalization. NULL
		// means the client expressed no level - which is not the same as asking
		// for the weakest one, so an empty string is stored as NULL.
		//
		// This records intent, not effect: a provider that ignores the field
		// leaves the column populated and the response unchanged. Reading it as
		// "how much this request reasoned" would be wrong for those upstreams.
		{"requests", "reasoning_effort", `ALTER TABLE requests ADD COLUMN reasoning_effort TEXT`},
		// Existing rows keep NULL, which reads back as "unknown ceiling" - the
		// same answer they gave before the column existed. The next catalog sync
		// fills them in.
		{"models", "max_output_tokens", `ALTER TABLE models ADD COLUMN max_output_tokens INTEGER`},
		// Long-context price bands, as a JSON array. A column rather than a
		// table because the bands are only ever read with their model, never
		// queried across models, and a join for a handful of rows would cost
		// more than the JSON does. Existing rows keep NULL, which reads back as
		// "no tiers" - the same answer they gave before the column existed, and
		// the next catalog sync fills in the ones that have them.
		{"models", "cost_tiers", `ALTER TABLE models ADD COLUMN cost_tiers TEXT`},
	}

	if _, err := d.applyColumnMigrations(ctx, migrations); err != nil {
		return err
	}

	// Rows priced before cost_source existed were all estimates. Run once: on
	// this instance the statement scanned 64k rows on every startup to change
	// nothing, because every row written since has carried a source.
	// The migration is marked done only when it actually matched something.
	// A fresh database has no priced rows at startup, and marking the work
	// complete there would mean a database restored from an old backup - or one
	// whose history was imported later - never gets the backfill at all.
	if err := d.runOnce(ctx, "cost_source_backfill", func() (bool, error) {
		result, err := d.db.ExecContext(ctx, `
			UPDATE requests
			SET cost_source = 'estimated'
			WHERE cost_usd IS NOT NULL AND (cost_source IS NULL OR cost_source = '')
		`)
		if err != nil {
			return false, err
		}
		changed, err := result.RowsAffected()
		if err != nil {
			// The count is an optimisation, not a correctness requirement:
			// without it the statement simply runs on the next startup too.
			return true, nil
		}
		return changed > 0, nil
	}); err != nil {
		return err
	}

	// Index the upstream channel, after the column above exists. A partial index
	// because only ClinePass ever writes one: the other platforms store NULL on
	// every row, and indexing those would grow the index for values no filter can
	// ask for. It lives here rather than in initSchema for the same reason the
	// column does - a database created before the column existed cannot be
	// indexed on it, and CREATE INDEX in the schema block would fail on exactly
	// the older installs the index is meant to help.
	_, err := d.db.ExecContext(ctx, `
		CREATE INDEX IF NOT EXISTS idx_requests_upstream_channel
		ON requests(upstream_channel) WHERE upstream_channel IS NOT NULL
	`)
	return err
}

// tableColumns reports which columns a table has, read from SQLite's own
// schema rather than inferred from an error message.
func (d *Database) tableColumns(ctx context.Context, table string) (map[string]bool, error) {
	rows, err := d.db.QueryContext(ctx, "SELECT name FROM pragma_table_info(?)", table)
	if err != nil {
		return nil, fmt.Errorf("read columns of %s: %w", table, err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]bool{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out[name] = true
	}
	return out, rows.Err()
}

// applyColumnMigrations adds each missing column. Shared by migrateColumns
// (the requests/models tables) and initSummaryRollup (the rollup's analytics
// columns, which arrived after the table existed on older databases).
func (d *Database) applyColumnMigrations(ctx context.Context, migrations []columnMigration) (added bool, err error) {
	present := map[string]map[string]bool{}
	for _, m := range migrations {
		columns, ok := present[m.table]
		if !ok {
			var err error
			columns, err = d.tableColumns(ctx, m.table)
			if err != nil {
				return false, err
			}
			present[m.table] = columns
		}
		if columns[m.column] {
			continue
		}
		if _, err := d.db.ExecContext(ctx, m.ddl); err != nil {
			// Two connections opening the same file at once both see the column
			// missing, and the second ALTER fails. That is not a broken schema -
			// the column exists, which is what this migration wanted. Ask SQLite
			// rather than reading the error text: the driver owns that wording.
			after, recheckErr := d.tableColumns(ctx, m.table)
			if recheckErr != nil {
				return false, fmt.Errorf("%s: %w", m.ddl, err)
			}
			if !after[m.column] {
				return false, fmt.Errorf("%s: %w", m.ddl, err)
			}
			slog.Info("column created by a concurrent opener", "table", m.table, "column", m.column)
		}
		added = true
		// Record it so a second ADD to the same table in this pass cannot
		// depend on the cache having been written before the DDL ran.
		columns[m.column] = true
	}
	return added, nil
}

// normalizeRequestCreatedAt rewrites the RFC3339 spelling older versions wrote
// through the provider usage sync into the column's own "YYYY-MM-DD HH:MM:SS"
// form (UTC). One spelling keeps the created_at index usable and makes the
// retention comparison correct; datetime() also handles any offset a
// hand-imported row may carry.
func (d *Database) normalizeRequestCreatedAt(ctx context.Context) error {
	return d.runOnce(ctx, "requests_created_at_v2", func() (bool, error) {
		res, err := d.db.ExecContext(ctx, `
			UPDATE requests
			SET created_at = datetime(created_at)
			WHERE created_at LIKE '%T%' AND datetime(created_at) IS NOT NULL
		`)
		if err != nil {
			return false, err
		}
		changed, err := res.RowsAffected()
		if err != nil {
			return false, err
		}
		// Keep runOnce's retry semantics: an old binary (or an import) can
		// still write the legacy spelling after this process first started, and
		// a zero-row scan on a clean database costs milliseconds at start-up.
		return changed > 0, nil
	})
}

// runOnce runs a data migration at most once per database, remembering it in
// schema_info. The statement stays in the binary so a database that predates
// the migration still gets it; only the repeat is skipped.
//
// A failure leaves no mark, so the next startup retries rather than skipping a
// migration that never completed. So does a run that changed nothing: an empty
// history at startup must not consume the one chance to backfill rows that
// arrive later.
func (d *Database) runOnce(ctx context.Context, key string, run func() (bool, error)) error {
	const prefix = "migration:"
	var done string
	err := d.db.QueryRowContext(ctx,
		`SELECT value FROM schema_info WHERE key = ?`, prefix+key).Scan(&done)
	if err == nil {
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("read migration mark %s: %w", key, err)
	}
	applied, err := run()
	if err != nil || !applied {
		return err
	}
	_, err = d.db.ExecContext(ctx,
		`INSERT OR REPLACE INTO schema_info (key, value) VALUES (?, 'done')`, prefix+key)
	if err != nil {
		return fmt.Errorf("record migration mark %s: %w", key, err)
	}
	return nil
}

// clearCatalogAPIKeys removes credentials written by versions that treated the
// catalog as a credential source. Runtime authentication is config-owned.
func (d *Database) clearCatalogAPIKeys(ctx context.Context) error {
	_, err := d.db.ExecContext(ctx, `UPDATE providers SET api_key = NULL WHERE api_key IS NOT NULL`)
	return err
}

// BackfillRequestCosts fills missing trustworthy per-request costs when the
// provider's prices are known. Unobserved usage and stored costs remain unchanged.
func (d *Database) BackfillRequestCosts(ctx context.Context) (int64, error) {
	baseline := ""
	if !d.analyticsBaseline.IsZero() {
		baseline = d.analyticsBaseline.Format(time.RFC3339Nano)
	}
	rows, err := d.db.QueryContext(ctx, `
		SELECT r.id, r.model, COALESCE(r.provider, ''),
		       COALESCE(r.input_tokens, 0),
		       COALESCE(r.output_tokens, 0),
		       COALESCE(r.cache_read_tokens, 0),
		       COALESCE(r.cache_creation_tokens, 0),
		       m.cost_input_per_m,
		       m.cost_output_per_m,
		       m.cost_tiers,
		       r.start_time
		FROM requests r
		LEFT JOIN models m ON m.name = r.model AND m.provider = COALESCE(NULLIF(r.provider, ''), 'opencode-go')
		WHERE r.cost_usd IS NULL
		  AND (r.details_known = 1 OR r.usage_trusted = 1)
		  AND (? = '' OR julianday(r.start_time) >= julianday(?) OR r.usage_trusted = 1)
	`, baseline, baseline)
	if err != nil {
		return 0, err
	}
	type requestCostRow struct {
		id   string
		cost float64
	}
	var pending []requestCostRow
	for rows.Next() {
		var id, model, provider, startTime string
		var input, output, cacheRead, cacheCreation int64
		var inputRate, outputRate sql.NullFloat64
		var tiersJSON sql.NullString
		if err := rows.Scan(&id, &model, &provider, &input, &output, &cacheRead, &cacheCreation, &inputRate, &outputRate, &tiersJSON, &startTime); err != nil {
			_ = rows.Close()
			return 0, err
		}
		cost, known := costForProviderTokensAt(provider, model, input, output, cacheRead, cacheCreation, inputRate, outputRate, parseRequestTime(startTime), decodeTiers(tiersJSON))
		if known {
			pending = append(pending, requestCostRow{id: id, cost: cost})
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return 0, err
	}
	if err := rows.Close(); err != nil {
		return 0, err
	}
	if len(pending) == 0 {
		return 0, nil
	}

	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	stmt, err := tx.PrepareContext(ctx, `UPDATE requests SET cost_usd = ?, cost_source = ? WHERE id = ? AND cost_usd IS NULL`)
	if err != nil {
		return 0, err
	}
	defer func() { _ = stmt.Close() }()

	var updated int64
	for _, row := range pending {
		res, err := stmt.ExecContext(ctx, row.cost, CostSourceEstimated, row.id)
		if err != nil {
			return 0, err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return 0, err
		}
		updated += n
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return updated, nil
}

// BackfillPeakMultipliers restores the peak flag on OpenCode Go rows that never
// had it set. Imported billing history arrives with the column default, so a
// request that fell inside the DeepSeek peak window is stored as off-peak and
// everything reading the column - the API, the detail view, analytics - reports
// the off-peak rate for a peak-billed request.
//
// The multiplier is recomputed with history.ProviderPeakMultiplier, the same
// rule live inserts use, so the peak schedule keeps one owner instead of a
// second copy in SQL. Rows already marked peak are left alone: our start_time
// can sit a second or two away from the platform's billing clock at a window
// boundary, and when the two disagree the platform's own figure is the billed
// one.
func (d *Database) BackfillPeakMultipliers(ctx context.Context) (int64, error) {
	// ponytail: rescans the not-yet-peak rows on every startup. A few thousand
	// rows cost nothing; add a schema_info marker if the table grows large.
	rows, err := d.db.QueryContext(ctx, `
		SELECT id, model, COALESCE(provider, ''), start_time
		FROM requests
		WHERE peak_multiplier <= 1
	`)
	if err != nil {
		return 0, err
	}
	type peakRow struct {
		id         string
		multiplier float64
	}
	var pending []peakRow
	for rows.Next() {
		var id, model, provider, startTime string
		if err := rows.Scan(&id, &model, &provider, &startTime); err != nil {
			_ = rows.Close()
			return 0, err
		}
		if multiplier := history.ProviderPeakMultiplier(provider, model, parseRequestTime(startTime)); multiplier > 1 {
			pending = append(pending, peakRow{id: id, multiplier: multiplier})
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return 0, err
	}
	if err := rows.Close(); err != nil {
		return 0, err
	}
	if len(pending) == 0 {
		return 0, nil
	}

	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	stmt, err := tx.PrepareContext(ctx, `UPDATE requests SET peak_multiplier = ? WHERE id = ? AND peak_multiplier <= 1`)
	if err != nil {
		return 0, err
	}
	defer func() { _ = stmt.Close() }()

	var updated int64
	for _, row := range pending {
		res, err := stmt.ExecContext(ctx, row.multiplier, row.id)
		if err != nil {
			return 0, err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return 0, err
		}
		updated += n
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return updated, nil
}

func (d *Database) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.db != nil {
		return d.db.Close()
	}
	return nil
}

func (d *Database) DB() *sql.DB {
	return d.db
}

func (d *Database) Path() string {
	return d.path
}

func (d *Database) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	return d.db.BeginTx(ctx, opts)
}

func expandPath(path string) string {
	if len(path) >= 2 && path[:2] == "~/" {
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		return filepath.Join(home, path[2:])
	}
	return path
}

// priceEntry defines a pricing rule for models whose id/name/display_name
// contains the match substring. Catalog seeding only fills absent Go rates.
//
// Tiers are rates that replace the base ones once the request's input tokens
// reach Size. Both platforms publish them (OpenCode Go "Qwen3.7 Plus (> 256K
// tokens)", CommandCode "Long context > 512K"), and they are not optional
// detail: a long-context request priced at the base rate can be off by 3x.
type priceEntry struct {
	Match      string      `json:"match"`
	Input      float64     `json:"input"`
	Output     float64     `json:"output"`
	CacheRead  float64     `json:"cache_read,omitempty"`
	CacheWrite float64     `json:"cache_write,omitempty"`
	Tiers      []priceTier `json:"tiers,omitempty"`
	// KeepStaticPeak marks a model whose payload states peak hours this parser
	// cannot express. Its seed rule is kept rather than dropped.
	KeepStaticPeak bool `json:"keep_static_peak,omitempty"`
}

// priceTier is one context-size band. Size is the threshold the band applies
// above, matching how both platforms word it ("Qwen3.7 Plus (> 256K tokens)",
// "Long context > 512K"): a request of exactly Size tokens still bills at the
// base rate, and the highest band the request exceeds wins.
type priceTier struct {
	Size       int64   `json:"size"`
	Input      float64 `json:"input"`
	Output     float64 `json:"output"`
	CacheRead  float64 `json:"cache_read,omitempty"`
	CacheWrite float64 `json:"cache_write,omitempty"`
}

// ratesFor returns the band that applies to a request consuming inputTokens
// input tokens. Each field falls back to the base rate independently, because
// the published tables leave cache columns blank for bands that do not change
// them - treating a blank as zero would price cache reads as free.
func (e priceEntry) ratesFor(inputTokens int64) (input, output, cacheRead, cacheWrite float64) {
	input, output, cacheRead, cacheWrite = e.Input, e.Output, e.CacheRead, e.CacheWrite
	best := int64(-1)
	var chosen *priceTier
	for i := range e.Tiers {
		if t := &e.Tiers[i]; inputTokens > t.Size && t.Size > best {
			best, chosen = t.Size, t
		}
	}
	if chosen == nil {
		return input, output, cacheRead, cacheWrite
	}
	input, output = chosen.Input, chosen.Output
	if chosen.CacheRead != 0 {
		cacheRead = chosen.CacheRead
	}
	if chosen.CacheWrite != 0 {
		cacheWrite = chosen.CacheWrite
	}
	return input, output, cacheRead, cacheWrite
}

//go:embed seed_prices_opencode_go.json
var openCodeGoPrices []byte

//go:embed seed_prices_commandcode.json
var commandCodePrices []byte

//go:embed seed_prices_cline_pass.json
var clinePassPrices []byte

//go:embed seed_prices_openrouter.json
var openRouterPrices []byte

//go:embed seed_prices_workbuddy.json
var workBuddyPrices []byte

// rateTableFiles maps a site's RateTable name to its embedded table. A platform
// absent from this map has no published prices, which is different from having
// prices of zero.
var rateTableFiles = map[string][]byte{
	site.OpenCodeGo:  openCodeGoPrices,
	site.CommandCode: commandCodePrices,
	site.ClinePass:   clinePassPrices,
	site.OpenRouter:  openRouterPrices,
	site.WorkBuddy:   workBuddyPrices,
}

// rateTables parses every embedded table once. Pricing runs per model per
// aggregation row, so re-unmarshalling on every call showed up as pure
// overhead.
var rateTables = sync.OnceValues(func() (map[string][]priceEntry, error) {
	out := make(map[string][]priceEntry, len(rateTableFiles))
	for name, raw := range rateTableFiles {
		var entries []priceEntry
		if err := json.Unmarshal(raw, &entries); err != nil {
			return nil, fmt.Errorf("parse %s price table: %w", name, err)
		}
		out[name] = entries
	}
	return out, nil
})

// PriceForProviderModel returns the published per-1M-token prices (USD) for a
// model on the platform that publishes them, matching the longest rule whose
// Match substring occurs in the model ID.
//
// The provider is part of the lookup, not a filter applied afterwards: the same
// model name carries different rates on different platforms, so a match found
// in the wrong table is worse than no match at all. An unknown or unpriced
// platform therefore returns ok=false, which callers report as an unknown cost
// rather than as free usage.
//
// This is independent of the catalog/models tables so cost figures are always
// available even when a model is absent from the catalog sync.
// inputTokens selects the context band: a model published with several bands
// bills the one its request reaches, so the same model has more than one
// correct price and the caller must say which. Pass 0 for the base band.
func PriceForProviderModel(provider, model string, inputTokens int64) (inputPerM, outputPerM, cacheReadPerM, cacheWritePerM float64, ok bool) {
	descriptor, known := site.Lookup(provider)
	if !known || descriptor.RateTable == "" || model == "" {
		return 0, 0, 0, 0, false
	}
	entries, published := tableFor(descriptor.RateTable)
	if !published {
		return 0, 0, 0, 0, false
	}
	// ok means "a rule matched this model", not "the platform has a table": a
	// platform with a table and no rule for this model is unpriced, and must
	// report unknown rather than free.
	ok = false
	bestLen := -1
	for _, e := range entries {
		if e.Match == "" {
			continue
		}
		if strings.Contains(strings.ToLower(model), strings.ToLower(e.Match)) && len(e.Match) > bestLen {
			bestLen = len(e.Match)
			inputPerM, outputPerM, cacheReadPerM, cacheWritePerM = e.ratesFor(inputTokens)
			ok = true
		}
	}
	return inputPerM, outputPerM, cacheReadPerM, cacheWritePerM, ok
}

// SeedDefaultModelPrices fills missing OpenCode Go catalog rates. Explicit zero
// rates, partial rates, and other providers' prices are left untouched.
//
// Prices are approximate current public list prices (per million tokens, USD)
// sourced from official provider documentation and pricing pages as of
// July 2026: OpenAI (GPT), Anthropic (Claude), Z.ai (GLM), Moonshot (Kimi),
// Alibaba (Qwen), xAI (Grok), DeepSeek, MiniMax, NVIDIA (Nemotron), and
// others. Free-tier variants are explicitly zeroed. Update
// seed_prices_opencode_go.json to refresh values; the JSON is embedded at build
// time.
//
// Only the OpenCode Go table is seeded here: this writes into the synced
// catalog, which carries OpenCode Go's models. CommandCode's models are priced
// straight from its own table at read time and never enter the catalog.
func (d *Database) SeedDefaultModelPrices(ctx context.Context) error {
	tables, err := rateTables()
	if err != nil {
		return err
	}
	entries := tables[site.OpenCodeGo]

	for _, e := range entries {
		if e.Match == "" {
			continue
		}
		_, err := d.db.ExecContext(ctx, `
			UPDATE models
			SET cost_input_per_m = ?, cost_output_per_m = ?
			WHERE provider IN ('', 'opencode-go')
			  AND cost_input_per_m IS NULL AND cost_output_per_m IS NULL
			  AND (id LIKE '%' || ? || '%'
			    OR name LIKE '%' || ? || '%'
			    OR display_name LIKE '%' || ? || '%')
		`, e.Input, e.Output, e.Match, e.Match, e.Match)
		if err != nil {
			return fmt.Errorf("seed price for %q: %w", e.Match, err)
		}
	}
	return nil
}
