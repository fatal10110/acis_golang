#!/bin/sh
# Regenerates ../../query_synthetic.golden and ../../query_shipped.golden by running the
# unmodified reference GeoEngine and PathFinder (see README.md). The door shaping is cut verbatim
# out of the reference door loader into DoorShape.java.tmpl.
# ACIS_ROOT is the directory holding aCis_gameserver/ and aCis_datapack/ (the shipped geodata and
# doors.xml); by default the parent of the Go repository. Nothing there is written.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=${ACIS_ROOT:-$(git -C "$here" rev-parse --show-toplevel)/..}
gs=$(cd "$root/aCis_gameserver" && pwd -P)
data=$(cd "$root/aCis_datapack/data" && pwd -P)
res=$(mktemp -d)
trap 'rm -rf "$res"' EXIT
docker run --rm -v "$gs:/gs:ro" -v "$data:/data:ro" -v "$here:/p:ro" -v "$res:/res" eclipse-temurin:21-jdk-alpine sh -c '
	set -e
	out=$(mktemp -d)
	tab=$(printf "\t")
	tr -d "\r" < /gs/java/net/sf/l2j/gameserver/data/xml/DoorData.java > $out/DoorData.src
	grep "^import net\.sf\.l2j" $out/DoorData.src > $out/imports
	sed -n "/^${tab}*final int posX = set.getInteger(\"posX\");\$/,/^${tab}*set.set(\"geoData\", GeoEngine.calculateGeoObject(inside));\$/p" $out/DoorData.src > $out/shape
	[ "$(grep -c "final int posX = set" $out/shape)" -eq 1 ] || { echo "door shaping block not found in the reference" >&2; exit 1; }
	[ "$(grep -c "calculateGeoObject" $out/shape)" -eq 1 ] || { echo "door shaping block has no end in the reference" >&2; exit 1; }
	[ "$(wc -l < $out/shape)" -le 80 ] || { echo "door shaping block grew in the reference" >&2; exit 1; }
	sed -e "/@@IMPORTS@@/{r $out/imports" -e "d}" -e "/@@SHAPE@@/{r $out/shape" -e "d}" /p/DoorShape.java.tmpl > $out/DoorShape.java
	javac -nowarn -d $out -cp "/gs/lib/*" -sourcepath /gs/java $out/DoorShape.java /p/GeoQueryOracle.java
	mkdir $out/synthetic
	(cd $out/synthetic && java -cp "$out:/gs/lib/*" GeoQueryOracle synthetic /res/query_synthetic.golden)
	(cd /gs && java -cp "$out:/gs/lib/*" GeoQueryOracle shipped /res/query_shipped.golden /data/geodata/ /data/xml/doors.xml)
	chmod 644 /res/*.golden' >&2
cp "$res/query_synthetic.golden" "$res/query_shipped.golden" "$here/../../"
