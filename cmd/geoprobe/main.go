// Command geoprobe evaluates a sample of geodata queries (height, canMove,
// line-of-sight, path) against the Go geo engine, and reports how well its
// answers agree with a previously captured dump of expected answers. A dump
// may also carry walk records: a player's straight walk replayed as a chain
// of position updates, named by its ID alone (see probe.Query.ID).
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/datadiff"
	"github.com/fatal10110/acis_golang/internal/gameserver/geo/geoconfig"
	"github.com/fatal10110/acis_golang/internal/gameserver/geo/probe"
	"github.com/fatal10110/acis_golang/shared/geo/engine"
	"github.com/fatal10110/acis_golang/shared/geo/geodata"
	"github.com/fatal10110/acis_golang/shared/geo/pathfind"
	"github.com/rs/zerolog"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// Exit codes: 0 means success — either a query sample was written, or a
// comparison against a captured dump found no differences. 1 means a
// requested comparison found differences; this is the code a script gates
// on. 2 means the command couldn't run at all (bad flags, a load or I/O
// failure).
const (
	exitOK        = 0
	exitDiffFound = 1
	exitError     = 2
)

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("geoprobe", flag.ContinueOnError)
	fs.SetOutput(stderr)

	geodataDir := fs.String("geodata", "", "path to a directory of geodata region files; defaults to -config's GeoDataPath")
	geoTypeFlag := fs.String("geotype", "", "geodata file format, L2OFF or L2J; defaults to -config's GeoDataType, then L2OFF")
	configPath := fs.String("config", "", "path to geoengine.properties, for geo engine options, pathfinding weights and geodata defaults")
	n := fs.Int("queries", 1000, "number of random queries to generate; ignored when -expected-dump is given")
	seed := fs.Uint64("seed", 1, "seed for the random query generator, for a reproducible sample")
	dumpPath := fs.String("dump", "", "path to write the evaluated queries and Go's answers to; defaults to stdout when generating")
	expectedDumpPath := fs.String("expected-dump", "", "path to a captured oracle dump; re-evaluates its queries against Go and reports agreement, instead of generating a random sample")
	allowEmptyGeodata := fs.Bool("allow-empty-geodata", false, "allow an empty geodata directory and run against the null engine")

	fs.Usage = func() {
		fmt.Fprintf(stderr, "Usage: %s -geodata=<dir> [-geotype=L2OFF|L2J] [-config=<geoengine.properties>] [-allow-empty-geodata] {[-queries=N] [-seed=S] | -expected-dump=<file>} [-dump=<file>]\n\n", fs.Name())
		fmt.Fprintln(stderr, "Without -expected-dump, evaluates -queries random queries against the Go geo engine and writes them, with Go's answers, to -dump or stdout.")
		fmt.Fprintln(stderr, "With -expected-dump, re-evaluates that file's queries against the Go geo engine and reports agreement with its recorded answers.")
		fmt.Fprintln(stderr)
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return exitError
	}

	var props *config.Properties
	if *configPath != "" {
		p, err := config.LoadFile(*configPath, config.StderrLogger())
		if err != nil {
			fmt.Fprintf(stderr, "geoprobe: load config: %v\n", err)
			return exitError
		}
		props = p
	}

	geoType := geodata.GeoType(*geoTypeFlag)
	if geoType == "" {
		geoType = geodata.L2OFF
		if props != nil {
			geoType = geodata.GeoType(props.String("GeoDataType", string(geodata.L2OFF)))
		}
	}

	dir := *geodataDir
	if dir == "" && props != nil {
		dir = props.String("GeoDataPath", "")
	}
	if dir == "" {
		fmt.Fprintln(stderr, "geoprobe: -geodata is required (or set GeoDataPath in -config)")
		return exitError
	}

	if !geoType.Valid() {
		fmt.Fprintf(stderr, "geoprobe: probe: unknown geodata type %q\n", geoType)
		return exitError
	}
	if !*allowEmptyGeodata {
		ok, err := hasLoadableGeodataFile(dir, geoType)
		if err != nil {
			fmt.Fprintf(stderr, "geoprobe: inspect geodata: %v\n", err)
			return exitError
		}
		if !ok {
			fmt.Fprintf(stderr, "geoprobe: no %s geodata files found in %s\n", geoType, dir)
			return exitError
		}
	}

	engineOptions, err := geoconfig.EngineOptions(props)
	if err != nil {
		fmt.Fprintf(stderr, "geoprobe: %v\n", err)
		return exitError
	}
	e, err := geodata.LoadEngine(dir, geoType, slog.New(zerolog.NewSlogHandler(zerolog.New(stderr).With().Timestamp().Logger())), engineOptions)
	if err != nil {
		fmt.Fprintf(stderr, "geoprobe: %v\n", err)
		return exitError
	}

	options := pathfind.DefaultOptions()
	if props != nil {
		if options, err = geoconfig.PathfindOptions(props); err != nil {
			fmt.Fprintf(stderr, "geoprobe: %v\n", err)
			return exitError
		}
	}
	finder := pathfind.New(e, options)

	queries, expectedRecords, exitCode := resolveQueries(stderr, *expectedDumpPath, *n, *seed)
	if exitCode != exitOK {
		return exitCode
	}

	records := make([]datadiff.Record, len(queries))
	for i, q := range queries {
		records[i] = probe.Evaluate(e, finder, q)
	}

	if *expectedDumpPath == "" {
		if err := writeDump(*dumpPath, stdout, records); err != nil {
			fmt.Fprintf(stderr, "geoprobe: %v\n", err)
			return exitError
		}
		return exitOK
	}

	if *dumpPath != "" {
		if err := writeDump(*dumpPath, nil, records); err != nil {
			fmt.Fprintf(stderr, "geoprobe: %v\n", err)
			return exitError
		}
	}

	report, err := datadiff.Compare(expectedRecords, records)
	if err != nil {
		fmt.Fprintf(stderr, "geoprobe: compare: %v\n", err)
		return exitError
	}
	printReport(stdout, report, len(queries))
	if !report.Equal() {
		return exitDiffFound
	}
	return exitOK
}

func hasLoadableGeodataFile(dir string, geoType geodata.GeoType) (bool, error) {
	for x := engine.TileXMin; x <= engine.TileXMax; x++ {
		for y := engine.TileYMin; y <= engine.TileYMax; y++ {
			if ok, err := fileExists(geodata.RegionPath(dir, geoType, x, y)); ok || err != nil {
				return ok, err
			}
		}
	}
	return false, nil
}

func fileExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}

// resolveQueries returns the queries to evaluate: parsed from
// expectedDumpPath's records when given, otherwise a fresh random sample.
// expectedRecords is non-nil only in the former case, for later
// comparison against Go's own evaluation of the same queries.
func resolveQueries(stderr io.Writer, expectedDumpPath string, n int, seed uint64) ([]probe.Query, []datadiff.Record, int) {
	if expectedDumpPath == "" {
		return probe.Random(n, seed), nil, exitOK
	}

	f, err := os.Open(expectedDumpPath)
	if err != nil {
		fmt.Fprintf(stderr, "geoprobe: open %s: %v\n", expectedDumpPath, err)
		return nil, nil, exitError
	}
	defer f.Close()

	expectedRecords, err := datadiff.ReadDump(f)
	if err != nil {
		fmt.Fprintf(stderr, "geoprobe: read %s: %v\n", expectedDumpPath, err)
		return nil, nil, exitError
	}

	queries := make([]probe.Query, len(expectedRecords))
	for i, r := range expectedRecords {
		q, err := probe.ParseQuery(r.ID)
		if err != nil {
			fmt.Fprintf(stderr, "geoprobe: %s: %v\n", expectedDumpPath, err)
			return nil, nil, exitError
		}
		queries[i] = q
	}
	return queries, expectedRecords, exitOK
}

// writeDump writes records in datadiff's canonical dump format to path, or
// to fallback when path is empty.
func writeDump(path string, fallback io.Writer, records []datadiff.Record) error {
	if path == "" {
		return datadiff.WriteDump(fallback, records)
	}
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	defer f.Close()
	return datadiff.WriteDump(f, records)
}

// printReport writes a human-readable summary of a comparison against total
// queries evaluated, including the overall agreement percentage.
func printReport(w io.Writer, report datadiff.Report, total int) {
	disagreements := len(report.Mismatches) + len(report.OnlyInWant) + len(report.OnlyInGot)
	agreement := 100.0
	if total > 0 {
		agreement = 100 * float64(total-disagreements) / float64(total)
	}
	fmt.Fprintf(w, "queries=%d agreement=%.2f%%\n", total, agreement)

	if report.Equal() {
		fmt.Fprintln(w, "no differences")
		return
	}
	for _, id := range report.OnlyInWant {
		fmt.Fprintf(w, "only in expected dump: %s\n", id)
	}
	for _, id := range report.OnlyInGot {
		fmt.Fprintf(w, "only in evaluated queries: %s\n", id)
	}
	for _, m := range report.Mismatches {
		for _, d := range m.Diffs {
			fmt.Fprintf(w, "%s: field %s: expected=%q got=%q\n", m.ID, d.Field, d.Want, d.Got)
		}
	}
}
