package sql

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	"github.com/fatal10110/acis_golang/internal/testsupport/datapack"
)

// loginTables are the shipped tables only the login server reads and writes.
var loginTables = []string{"accounts", "gameservers"}

var shippedSQLComment = regexp.MustCompile(`(?s)/\*.*?\*/|(?m:(?:--[ \t]|#)[^\n]*)`)

// shippedSchema returns the CREATE TABLE statement of each file in the
// datapack's sql directory, loginTables excepted.
func shippedSchema(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(datapack.Path(t, "sql"), "*.sql"))
	if err != nil {
		t.Fatalf("list shipped schema: %v", err)
	}
	var stmts []string
	for _, file := range files {
		if slices.Contains(loginTables, strings.TrimSuffix(filepath.Base(file), ".sql")) {
			continue
		}
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read shipped schema: %v", err)
		}
		text := shippedSQLComment.ReplaceAllString(string(data), " ")
		start := strings.Index(strings.ToUpper(text), "CREATE TABLE")
		if start < 0 {
			t.Fatalf("no CREATE TABLE statement in %s", file)
		}
		stmt, _, _ := strings.Cut(text[start:], ";")
		stmts = append(stmts, stmt)
	}
	return stmts
}

// TestRequiredSchemaMatchesDatapack holds requiredSchema to the shipped
// schema in both directions: every table and column it lists is shipped, and
// every shipped one outside loginTables is listed.
func TestRequiredSchemaMatchesDatapack(t *testing.T) {
	db := dbtest.NewDB(t, shippedSchema(t)...)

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
		for _, column := range strings.Fields(tbl.columns) {
			required = append(required, tbl.table+"."+column)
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

// TestCheckSchemaNamesEveryMissingTableAndColumn pins the one refusal: every
// missing table and column is named at once, and extra ones are ignored.
func TestCheckSchemaNamesEveryMissingTableAndColumn(t *testing.T) {
	db := dbtest.NewDB(t, shippedSchema(t)...)
	for _, stmt := range []string{
		"DROP TABLE characters",
		"DROP TABLE clan_wars",
		"ALTER TABLE items DROP COLUMN loc_data",
		"ALTER TABLE pets DROP COLUMN fed",
		"ALTER TABLE items ADD COLUMN extra INT",
		"CREATE TABLE extra_table (id INT)",
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}

	err := CheckSchema(context.Background(), db)
	if err == nil {
		t.Fatal("CheckSchema accepted a database lacking tables and columns")
	}
	want := "database schema lacks table characters, table clan_wars, column items.loc_data, column pets.fed; " +
		"add them as the datapack's sql/<table>.sql files define them"
	if err.Error() != want {
		t.Errorf("CheckSchema = %q, want %q", err, want)
	}
}
