#!/usr/bin/env bash
# Fails when the compiler fused a float multiply and an add or subtract into
# one instruction anywhere in this module or in shared/.
#
# A fused x*y+z rounds once; the server's results round the product first, then
# the sum, and the two differ in the last bit, which a truncation or a
# threshold turns into a different integer. arm64 (the deploy host) and amd64
# GOAMD64=v3 fuse; the amd64 v1 the tests run on never does, so no test run
# there can notice a new site. Write float64(x*y)+z: the conversion forces the
# rounding.
#
# It compiles every package for both targets and reads the compiler's assembly
# listing (go build -gcflags=-S). A function listed in .github/fma-allow.txt
# (symbol, a tab, the reason) may fuse; an entry that no longer matches
# anything fails too. Test files are not compiled.
set -euo pipefail

# go build -toolexec runs this script again around every tool, as
# "--toolexec <tag> <tool> <args>". The listing is gigabytes and the build
# cache keeps whatever the compiler prints, so only the fused instructions
# ("fused<TAB>symbol<TAB>file:line<TAB>instruction") and diagnostics pass.
if [ "${1:-}" = --toolexec ]; then
	tag="$2"
	shift 2
	[[ "$1" == */compile ]] || exec "$@"
	if [[ " $* " == *" -V=full "* ]]; then
		# The Go command keys its cache on this line. The tag keeps the cut
		# listings apart from other builds' entries, and from those of an
		# older version of this script.
		version="$("$@")"
		echo "$version fma-check-$tag"
		exit
	fi
	"$@" | awk -F '\t' '
		/^\t/ {
			if ($3 ~ /^V?FN?M(ADD|SUB)/ && $2 ~ /\(.*:[0-9]+\)$/) {
				at = $2
				sub(/^[^(]*\(/, "", at)
				sub(/\)$/, "", at)
				print "fused\t" sym "\t" at "\t" $3
			}
			next
		}
		/ STEXT / { sym = $0; sub(/ STEXT .*/, "", sym); next }
		/\.go:[0-9]+(:[0-9]+)?: / { print }
	'
	exit
fi

root="$(cd "$(dirname "$0")/../.." && pwd)"
self="$root/.github/scripts/$(basename "$0")"
allow="$root/.github/fma-allow.txt"
tag="$(sha256sum "$self" | cut -c1-12)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

# A module that is known to fuse: an add on both targets, a subtract on arm64.
# If the scan does not see them, it is blind and an empty listing means
# nothing.
mkdir "$tmp/canary"
printf 'module canary\n\ngo 1.26.0\n' >"$tmp/canary/go.mod"
cat >"$tmp/canary/canary.go" <<'EOF'
package canary

func Add(a, b, c float64) float64 { return a*b + c }

func Sub(a, b, c float64) float64 { return c - a*b }
EOF

# scan DIR PATTERN OUT writes into OUT the fused instructions of the packages
# of the module at DIR matching PATTERN, built for the target in the
# environment.
scan() {
	(cd "$1" && go build -toolexec "'$self' --toolexec $tag" -gcflags="$2=-S" ./...) >"$3.log" 2>&1 || {
		grep -v '^fused' "$3.log" >&2
		echo "fma-check: the build of $1 failed" >&2
		return 1
	}
	# grep exits 1 when nothing matches, which is the passing case.
	{ grep '^fused' "$3.log" || true; } | cut -f2- | sort -u >"$3"
}

: >"$tmp/found"
for target in arm64 amd64/v3; do
	export GOOS=linux CGO_ENABLED=0 GOARCH="${target%/*}"
	if [ "$target" = amd64/v3 ]; then export GOAMD64=v3; fi

	scan "$tmp/canary" canary "$tmp/canary.$GOARCH"
	canaries=(canary.Add)
	if [ "$GOARCH" = arm64 ]; then canaries+=(canary.Sub); fi
	for fn in "${canaries[@]}"; do
		grep -q "^$fn	" "$tmp/canary.$GOARCH" || {
			echo "fma-check: $target: the scan did not see the fused instruction in $fn" >&2
			exit 1
		}
	done

	i=0
	for dir in "$root" "$root/shared"; do
		i=$((i + 1))
		scan "$dir" 'github.com/fatal10110/acis_golang/...' "$tmp/$GOARCH.$i"
		awk -v target="$target" '{ print target "\t" $0 }' "$tmp/$GOARCH.$i" >>"$tmp/found"
	done
done

# Report every finding outside the allow list, and every allow entry nothing
# used.
awk -F '\t' -v root="$root/" '
	FILENAME == ARGV[1] {
		if ($0 ~ /^[[:space:]]*(#|$)/) next
		if (NF < 2 || $2 == "") { print "fma-check: allow entry without a reason: " $0; bad = 1; next }
		allowed[$1] = 1
		next
	}
	$2 in allowed { used[$2] = 1; next }
	{
		at = $3
		if (index(at, root) == 1) at = substr(at, length(root) + 1)
		print "fused: " $1 "  " at "  " $4 "  in " $2
		bad = 1
	}
	END {
		for (sym in allowed) if (!(sym in used)) { print "fma-check: allow entry matches nothing, remove it: " sym; bad = 1 }
		exit bad
	}
' "$allow" "$tmp/found" >"$tmp/report" || {
	cat "$tmp/report"
	echo
	echo "fma-check: failed. Round each product before the add: float64(x*y)+z."
	echo "A product inlined from another function is reported at the add: round it where it is made."
	exit 1
}
echo "fma-check: no fused multiply-add outside the allow list (arm64, amd64/v3)"
