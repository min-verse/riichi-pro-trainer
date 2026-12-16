package store

// STUB (all commented out): a persistent database behind the Store interface.
//
// To switch it on:
//  1. go get github.com/jackc/pgx/v5   (its database/sql adapter is pgx/v5/stdlib)
//  2. delete the comment markers below and the "postgres" line's error in open.go,
//     replacing it with:  case "postgres": return NewPostgres(os.Getenv("DATABASE_URL"))
//  3. run the SQL schema below once (or add a migration tool)
//  4. set PROGRESS_STORE=postgres and DATABASE_URL=postgres://user:pass@host/db
//
// Why store the progress as one JSON column ("jsonb") for now: the server does
// not look inside it (see store.go), so the web app can change its progress
// format without a database migration. The per-user home page (docs/STORAGE.md)
// would later read the same column, or a reporting table filled from it.
//
// Schema:
//
//	CREATE TABLE IF NOT EXISTS progress (
//	    user_id    text        PRIMARY KEY,
//	    data       jsonb       NOT NULL,
//	    updated_at timestamptz NOT NULL DEFAULT now()
//	);
//
// Go note: database/sql is the standard library's database API; the driver
// (pgx here) is registered by a blank import and the rest of the code does not
// mention it. *sql.DB is safe for concurrent use and manages a connection pool.
//
// import (
//	"context"
//	"database/sql"
//	"errors"
//
//	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" driver
// )
//
// type Postgres struct{ db *sql.DB }
//
// func NewPostgres(url string) (*Postgres, error) {
//	db, err := sql.Open("pgx", url)
//	if err != nil {
//		return nil, err
//	}
//	db.SetMaxOpenConns(5) // free-tier databases allow few connections
//	return &Postgres{db: db}, db.Ping()
// }
//
// func (p *Postgres) Kind() string { return "postgres" }
//
// func (p *Postgres) Load(ctx context.Context, u UserID) (Progress, error) {
//	var raw []byte
//	err := p.db.QueryRowContext(ctx, `SELECT data FROM progress WHERE user_id = $1`, string(u)).Scan(&raw)
//	if errors.Is(err, sql.ErrNoRows) {
//		return nil, ErrNotFound
//	}
//	return raw, err
// }
//
// func (p *Postgres) Save(ctx context.Context, u UserID, pr Progress) error {
//	if err := Validate(u, pr); err != nil {
//		return err
//	}
//	// "Upsert": insert, or replace when the user already has a row.
//	_, err := p.db.ExecContext(ctx, `
//		INSERT INTO progress (user_id, data) VALUES ($1, $2)
//		ON CONFLICT (user_id) DO UPDATE SET data = EXCLUDED.data, updated_at = now()`,
//		string(u), []byte(pr))
//	return err
// }
//
// func (p *Postgres) Delete(ctx context.Context, u UserID) error {
//	_, err := p.db.ExecContext(ctx, `DELETE FROM progress WHERE user_id = $1`, string(u))
//	return err
// }
//
// TEST IT with the shared contract in store_test.go: add Postgres to the list
// of stores that runStoreContract runs against (use a throw-away database).
