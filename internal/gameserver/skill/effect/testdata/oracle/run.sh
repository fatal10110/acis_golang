#!/bin/sh
# Regenerates ../calc_order.golden: the reference's stat calculator results,
# from Calculator and its modifier functions compiled unmodified against the
# stubs in stub/. ACIS_JAVA points at the reference source root (the directory
# holding net/); by default it is the aCis_gameserver checkout next to the Go
# repository.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(git -C "$here" rev-parse --show-toplevel)
ref=${ACIS_JAVA:-$root/../aCis_gameserver/java}
docker run --rm -v "$ref:/ref:ro" -v "$here:/p:ro" -w /p eclipse-temurin:21-jdk-alpine sh -c '
	set -e
	out=$(mktemp -d)
	javac -nowarn -encoding UTF-8 -d $out -sourcepath /p/stub:/ref CalcOrderProbe.java
	java -cp $out CalcOrderProbe' > "$here/../calc_order.golden.tmp"
mv "$here/../calc_order.golden.tmp" "$here/../calc_order.golden"
