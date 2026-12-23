package db

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// Table is a table a server needs, with its columns space-separated. It is an
// alias of the unnamed struct, so a server can list its tables as bare pairs.
type Table = struct{ Name, Columns string }

// CheckSchema refuses a database that lacks any table or column of required,
// naming all of them in one error, in the order required lists them. It
// ignores any other table or column, and changes nothing.
func CheckSchema(ctx context.Context, pool *sql.DB, required []Table) error {
	present, err := columnsByTable(ctx, pool)
	if err != nil {
		return fmt.Errorf("read database schema: %w", err)
	}
	var missing []string
	for _, t := range required {
		columns, ok := present[t.Name]
		if !ok {
			missing = append(missing, "table "+t.Name)
			continue
		}
		for _, column := range strings.Fields(t.Columns) {
			// Column names are matched without letter case, as MariaDB does.
			if !columns[strings.ToLower(column)] {
				missing = append(missing, "column "+t.Name+"."+column)
			}
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("database schema lacks %s; add them as the datapack's sql/<table>.sql files define them",
			strings.Join(missing, ", "))
	}
	return nil
}

// columnsByTable returns the columns of each table of pool's database,
// lower-cased.
func columnsByTable(ctx context.Context, pool *sql.DB) (map[string]map[string]bool, error) {
	rows, err := pool.QueryContext(ctx,
		`SELECT table_name, column_name FROM information_schema.columns WHERE table_schema = DATABASE()`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tables := map[string]map[string]bool{}
	for rows.Next() {
		var table, column string
		if err := rows.Scan(&table, &column); err != nil {
			return nil, err
		}
		if tables[table] == nil {
			tables[table] = map[string]bool{}
		}
		tables[table][strings.ToLower(column)] = true
	}
	return tables, rows.Err()
}
