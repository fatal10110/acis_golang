package sql

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	"github.com/fatal10110/acis_golang/internal/testsupport/datapack"
)

// TestRequiredSchemaMatchesDatapack holds requiredSchema to the shipped
// schema of the login server's tables in both directions: every table and
// column it lists is shipped, and every shipped one of those tables is listed.
func TestRequiredSchemaMatchesDatapack(t *testing.T) {
	dir := datapack.Path(t, "sql")
	var stmts []string
	for _, file := range []string{"accounts.sql", "gameservers.sql"} {
		data, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			t.Fatalf("read shipped schema: %v", err)
		}
		stmts = append(stmts, string(data))
	}
	db := dbtest.NewDB(t, stmts...)

	rows, err := db.Query(`SELECT table_name, column_name FROM information_schema.columns
		WHERE table_schema = DATABASE()`)
	if err != nil {
		t.Fatalf("read shipped columns: %v", err)
	}
	defer rows.Close()
	var shipped []string
	for rows.Next() {
		var table, column string
		if err := rows.Scan(&table, &column); err != nil {
			t.Fatalf("read shipped columns: %v", err)
		}
		shipped = append(shipped, table+"."+column)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read shipped columns: %v", err)
	}

	var required []string
	for _, tbl := range requiredSchema {
		for _, column := range strings.Fields(tbl.Columns) {
			required = append(required, tbl.Name+"."+column)
		}
	}

	for _, c := range shipped {
		if !slices.Contains(required, c) {
			t.Errorf("shipped column %s is not in requiredSchema", c)
		}
	}
	for _, c := range required {
		if !slices.Contains(shipped, c) {
			t.Errorf("requiredSchema column %s is not shipped", c)
		}
	}

	if err := CheckSchema(context.Background(), db); err != nil {
		t.Errorf("CheckSchema on the shipped schema: %v", err)
	}
}
