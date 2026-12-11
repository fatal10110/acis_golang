#!/usr/bin/env bash
# Runs the tests that compare float math against values a fused multiply-add
# would change. The test shards build amd64 v1, which never fuses, so CI runs
# these on an arm64 runner and with GOAMD64=v3. A listed test that did not run
# and pass fails the script, so a rename cannot empty the check.
set -euo pipefail

cd "$(dirname "$0")/../.."
log="$(mktemp)"
trap 'rm -f "$log"' EXIT

# run MODULE_DIR 'TestA|TestB' PKG...
run() {
	local dir=$1 tests=$2 name
	shift 2
	go test -C "$dir" -count=1 -v -run "^($tests)\$" "$@" | tee "$log"
	for name in ${tests//|/ }; do
		if ! grep -q "^--- PASS: $name " "$log"; then
			echo "::error::$name did not run and pass"
			exit 1
		fi
	done
}

run . 'TestCalculatorMatchesReferenceProbe|TestDocksMatchReferenceProbe|TestAdjustedBoardingPointRoundsProductFirst|TestAngleFromRoundsDegreesFirst' \
	./internal/gameserver/skill/effect ./internal/gameserver/boat ./internal/gameserver/script
run shared 'TestAdvanceRoundsEachProduct|TestPointSegmentDistSqRoundsEachProduct|TestFlyMatchesReferenceProbe|TestQueriesMatchReferenceOnSyntheticRegion' \
	./geo/walk ./model/geometry ./geo/engine
