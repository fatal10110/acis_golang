#!/usr/bin/env bash
# Reads the test shards out of .github/workflows/go.yml, the one place that
# names them, so the shard matrix and what is derived from it cannot drift.
#
#   test-shards.sh suites   print the packages the `suites` shard runs: every
#                           tests/ package no other inline shard runs
#   test-shards.sh check    fail unless every tests/ package runs on the real
#                           pool (a `pool:` list) or is named, with its
#                           reason, in POOL_EXCLUDED, and not both; and
#                           unless every `tests: serial` shard has a
#                           `tests: parallel` twin on the same package, and
#                           the reverse
#   test-shards.sh serial PKG
#                           print a -run/-skip pattern naming PKG's top-level
#                           tests whose body never calls t.Parallel()
set -euo pipefail

workflow="$(dirname "${BASH_SOURCE[0]}")/../workflows/go.yml"

# shard_lists KEY prints the packages every shard lists under KEY (`pkgs` or
# `pool`), one per line; the `suites` placeholder is not a package.
shard_lists() {
  awk -v key="$1:" '$1 == key && $2 != "suites" { for (i = 2; i <= NF; i++) print $i }' "$workflow"
}

# pool_excluded prints the name of each tests/ package POOL_EXCLUDED lists,
# one per line: the block's lines read `name: reason`.
pool_excluded() {
  awk '
    $1 == "POOL_EXCLUDED:" { inblock = 1; match($0, /^ */); keyindent = RLENGTH; next }
    inblock && NF == 0 { next }
    inblock {
      match($0, /^ */)
      if (RLENGTH <= keyindent) exit
      if (indent == 0) indent = RLENGTH
      if (RLENGTH < indent) exit
      name = $1
      sub(/:$/, "", name)
      print name
    }
  ' "$workflow"
}

# split_shards prints `KIND PKGS` for every shard with a `tests:` key, KIND
# being its value and PKGS its `pool` list.
split_shards() {
  awk '
    $1 == "-" && $2 == "name:" { if (kind != "") print kind, pkgs; kind = ""; pkgs = "" }
    $1 == "pool:" { pkgs = $2; for (i = 3; i <= NF; i++) pkgs = pkgs " " $i }
    $1 == "tests:" { kind = $2 }
    END { if (kind != "") print kind, pkgs }
  ' "$workflow"
}

# serial_tests PKG prints, one per line, the top-level tests of PKG whose
# body has no `t.Parallel()` line of its own. A test this misreads (another
# signature, a call further in) only lands on the other half of the split:
# the serial half runs these names and the parallel half skips them.
serial_tests() {
  awk '
    /^func Test[A-Za-z0-9_]*\(t \*testing\.T\) \{$/ { name = substr($2, 1, index($2, "(") - 1); par = 0; next }
    name != "" && /^\tt\.Parallel\(\)$/ { par = 1 }
    name != "" && /^}$/ { if (!par) print name; name = "" }
  ' "$1"/*_test.go
}

# tests_packages prints every tests/ package as ./tests/<name>.
tests_packages() {
  go list -f '{{.Dir}}' ./tests/... | sed "s|^$PWD/|./|"
}

case "${1:-}" in
suites)
  tests_packages | grep -vxFf <(shard_lists pkgs)
  ;;
check)
  status=0
  pooled="$(shard_lists pool | tr ' ' '\n' | sort -u)"
  excluded="$(pool_excluded | sed 's|^|./tests/|' | sort -u)"
  all="$(tests_packages | sort -u)"
  for pkg in $all; do
    in_pool=0 in_excluded=0
    grep -qxF "$pkg" <<<"$pooled" && in_pool=1
    grep -qxF "$pkg" <<<"$excluded" && in_excluded=1
    if [ "$in_pool" = 0 ] && [ "$in_excluded" = 0 ]; then
      echo "$pkg is on no real-pool shard and not in POOL_EXCLUDED: add it to a pool shard, or list it with its reason" >&2
      status=1
    elif [ "$in_pool" = 1 ] && [ "$in_excluded" = 1 ]; then
      echo "$pkg is on a real-pool shard and also in POOL_EXCLUDED: drop the exclusion" >&2
      status=1
    fi
  done
  for pkg in $pooled $excluded; do
    case "$pkg" in ./tests/*) ;; *) continue ;; esac
    grep -qxF "$pkg" <<<"$all" || { echo "$pkg is named in the workflow but is not a tests/ package" >&2; status=1; }
  done
  splits="$(split_shards | sort -u)"
  while read -r kind pkgs; do
    case "$kind" in
    "") continue ;;
    serial) twin=parallel ;;
    parallel) twin=serial ;;
    *) echo "tests: $kind on pool $pkgs is neither serial nor parallel" >&2; status=1; continue ;;
    esac
    grep -qxF "$twin $pkgs" <<<"$splits" || { echo "the tests: $kind shard on $pkgs has no tests: $twin twin, so half its tests run nowhere" >&2; status=1; }
  done <<<"$splits"
  exit "$status"
  ;;
serial)
  [ "$#" = 2 ] || { echo "usage: ${0##*/} serial PKG (one package)" >&2; exit 2; }
  names="$(serial_tests "$2")"
  [ -n "$names" ] || { echo "$2 has no serial top-level test to split off" >&2; exit 1; }
  echo "^($(paste -sd'|' <<<"$names"))\$"
  ;;
*)
  echo "usage: ${0##*/} suites|check|serial PKG" >&2
  exit 2
  ;;
esac
