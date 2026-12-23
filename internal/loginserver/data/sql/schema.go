package sql

import (
	"context"
	"database/sql"

	commonsdb "github.com/fatal10110/acis_golang/internal/commons/db"
)

// requiredSchema is every table of the shipped schema the login server reads
// and writes, with its columns. The game server's tables are not part of it.
var requiredSchema = []commonsdb.Table{
	{"accounts", "login password last_active access_level last_server"},
	{"gameservers", "server_id hexid host"},
}

// CheckSchema refuses a database that lacks any table or column of
// requiredSchema, naming all of them in one error. It ignores any other table
// or column, and changes nothing.
func CheckSchema(ctx context.Context, db *sql.DB) error {
	return commonsdb.CheckSchema(ctx, db, requiredSchema)
}
