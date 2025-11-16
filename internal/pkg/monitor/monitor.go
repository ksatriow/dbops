package monitor

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
)

// Options specify how to connect and what to output.
type Options struct {
	JSON bool

	Host     string
	Port     int
	User     string
	Password string
	DBName   string

	// Filters
	Limit         int
	MinDurationMs int
}

type SlowQuery struct {
	Query        string  `json:"query"`
	Calls        int64   `json:"calls,omitempty"`
	TotalTimeMs  float64 `json:"total_time_ms,omitempty"`
	MeanTimeMs   float64 `json:"mean_time_ms,omitempty"`
	Rows         int64   `json:"rows,omitempty"`
	Current      bool    `json:"current"`       // true if currently running
	DurationMs   float64 `json:"duration_ms"`   // for current queries
	Database     string  `json:"database_name"` // db/schema
	User         string  `json:"user,omitempty"`
	State        string  `json:"state,omitempty"`
}

// PostgresSlowQueries returns a combined view of:
//   - historical slow queries via pg_stat_statements (if available)
//   - currently running long queries via pg_stat_activity
func PostgresSlowQueries(opts Options) error {
	if opts.Host == "" {
		opts.Host = "127.0.0.1"
	}
	if opts.Port == 0 {
		opts.Port = 5432
	}
	if opts.User == "" {
		opts.User = "postgres"
	}
	if opts.DBName == "" {
		opts.DBName = "postgres"
	}
	if opts.Limit == 0 {
		opts.Limit = 10
	}
	if opts.MinDurationMs == 0 {
		opts.MinDurationMs = 500
	}

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		opts.User, opts.Password, opts.Host, opts.Port, opts.DBName)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	var results []SlowQuery

	// Historical slow queries from pg_stat_statements
	hist, err := fetchPgStatStatements(ctx, db, opts)
	if err == nil {
		results = append(results, hist...)
	}

	// Currently running slow queries from pg_stat_activity
	curr, err := fetchPgStatActivity(ctx, db, opts)
	if err == nil {
		results = append(results, curr...)
	}

	return outputSlowQueries("postgres", results, opts.JSON)
}

// MySQLSlowQueries returns currently running queries and, if available,
// historical aggregates from performance_schema.
func MySQLSlowQueries(opts Options) error {
	if opts.Host == "" {
		opts.Host = "127.0.0.1"
	}
	if opts.Port == 0 {
		opts.Port = 3306
	}
	if opts.User == "" {
		opts.User = "root"
	}
	if opts.DBName == "" {
		opts.DBName = ""
	}
	if opts.Limit == 0 {
		opts.Limit = 10
	}
	if opts.MinDurationMs == 0 {
		opts.MinDurationMs = 500
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s",
		opts.User, opts.Password, opts.Host, opts.Port, opts.DBName)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	var results []SlowQuery

	// Current long-running queries from processlist
	curr, err := fetchMySQLProcesslist(ctx, db, opts)
	if err == nil {
		results = append(results, curr...)
	}

	// Historical from performance_schema if available
	hist, err := fetchMySQLPerformanceSchema(ctx, db, opts)
	if err == nil {
		results = append(results, hist...)
	}

	return outputSlowQueries("mysql", results, opts.JSON)
}

func fetchPgStatStatements(ctx context.Context, db *sql.DB, opts Options) ([]SlowQuery, error) {
	q := `
SELECT query,
       calls,
       total_time,
       mean_time,
       rows
FROM pg_stat_statements
ORDER BY mean_time DESC
LIMIT $1;
`
	rows, err := db.QueryContext(ctx, q, opts.Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []SlowQuery
	for rows.Next() {
		var sq SlowQuery
		if err := rows.Scan(&sq.Query, &sq.Calls, &sq.TotalTimeMs, &sq.MeanTimeMs, &sq.Rows); err != nil {
			return nil, err
		}
		sq.Current = false
		sq.Database = opts.DBName
		out = append(out, sq)
	}
	return out, rows.Err()
}

func fetchPgStatActivity(ctx context.Context, db *sql.DB, opts Options) ([]SlowQuery, error) {
	q := `
SELECT datname,
       usename,
       state,
       now() - query_start AS duration,
       query
FROM pg_stat_activity
WHERE state = 'active'
ORDER BY duration DESC
LIMIT $1;
`
	rows, err := db.QueryContext(ctx, q, opts.Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []SlowQuery
	for rows.Next() {
		var datname, usename, state, query string
		var duration time.Duration
		if err := rows.Scan(&datname, &usename, &state, &duration, &query); err != nil {
			return nil, err
		}
		ms := float64(duration.Milliseconds())
		if ms < float64(opts.MinDurationMs) {
			continue
		}
		out = append(out, SlowQuery{
			Query:      query,
			Current:    true,
			DurationMs: ms,
			Database:   datname,
			User:       usename,
			State:      state,
		})
	}
	return out, rows.Err()
}

func fetchMySQLProcesslist(ctx context.Context, db *sql.DB, opts Options) ([]SlowQuery, error) {
	q := `
SELECT ID, USER, HOST, DB, TIME, STATE, INFO
FROM information_schema.processlist
WHERE COMMAND != 'Sleep'
ORDER BY TIME DESC
LIMIT ?;
`
	rows, err := db.QueryContext(ctx, q, opts.Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []SlowQuery
	for rows.Next() {
		var (
			id     sql.NullInt64
			user   sql.NullString
			host   sql.NullString
			dbname sql.NullString
			seconds sql.NullInt64
			state  sql.NullString
			info   sql.NullString
		)
		if err := rows.Scan(&id, &user, &host, &dbname, &seconds, &state, &info); err != nil {
			return nil, err
		}
		if !seconds.Valid || seconds.Int64*1000 < int64(opts.MinDurationMs) {
			continue
		}
		out = append(out, SlowQuery{
			Query:      info.String,
			Current:    true,
			DurationMs: float64(seconds.Int64 * 1000),
			Database:   dbname.String,
			User:       user.String,
			State:      state.String,
		})
	}
	return out, rows.Err()
}

func fetchMySQLPerformanceSchema(ctx context.Context, db *sql.DB, opts Options) ([]SlowQuery, error) {
	// Try to read from performance_schema, if enabled
	q := `
SELECT DIGEST_TEXT,
       COUNT_STAR,
       SUM_TIMER_WAIT/1000000000000 AS total_time_ms,
       (SUM_TIMER_WAIT/1000000000000)/COUNT_STAR AS mean_time_ms
FROM performance_schema.events_statements_summary_by_digest
ORDER BY mean_time_ms DESC
LIMIT ?;
`
	rows, err := db.QueryContext(ctx, q, opts.Limit)
	if err != nil {
		// performance_schema might be disabled; treat as non-fatal.
		return nil, err
	}
	defer rows.Close()

	var out []SlowQuery
	for rows.Next() {
		var sq SlowQuery
		if err := rows.Scan(&sq.Query, &sq.Calls, &sq.TotalTimeMs, &sq.MeanTimeMs); err != nil {
			return nil, err
		}
		sq.Current = false
		out = append(out, sq)
	}
	return out, rows.Err()
}

func outputSlowQueries(prefix string, queries []SlowQuery, jsonOut bool) error {
	if jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(queries)
	}

	for _, q := range queries {
		scope := "historical"
		if q.Current {
			scope = "current"
		}
		fmt.Printf("[%s][%s] db=%s user=%s duration_ms=%.2f mean_time_ms=%.2f calls=%d\n",
			prefix, scope, q.Database, q.User, q.DurationMs, q.MeanTimeMs, q.Calls)
		fmt.Printf("  %s\n\n", q.Query)
	}
	return nil
}


