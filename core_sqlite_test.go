package news

import (
	"database/sql"

	"github.com/mattn/go-sqlite3"
	"github.com/oklog/ulid/v2"
)

// coreSQLite is SQLite as core runs the app's migrations: with gen_ulid(),
// which core registers on every connection (its seeds make ULIDs).
const coreSQLite = "sqlite3_core"

func init() {
	sql.Register(coreSQLite, &sqlite3.SQLiteDriver{ConnectHook: func(c *sqlite3.SQLiteConn) error {
		return c.RegisterFunc("gen_ulid", func() string { return ulid.Make().String() }, false)
	}})
}
