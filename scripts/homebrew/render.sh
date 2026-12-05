#!/bin/sh
# Prints the Homebrew formula for a release:
#   scripts/homebrew/render.sh <version> <checksums.txt>
# Version has no leading "v". Fails if checksums.txt lacks a required binary.
set -eu
version="${1:?usage: render.sh <version> <checksums.txt>}"
checksums="${2:?usage: render.sh <version> <checksums.txt>}"
version="${version#v}"
here="$(dirname "$0")"

expr="s/@VERSION@/$version/g"
for pair in \
	"darwin-arm64:DARWIN_ARM64" \
	"darwin-amd64:DARWIN_AMD64" \
	"linux-arm64:LINUX_ARM64" \
	"linux-amd64:LINUX_AMD64"
do
	file="subflat-${pair%%:*}"
	tag="${pair##*:}"
	sha="$(awk -v f="$file" '$2 == f || $2 == "*" f { print $1 }' "$checksums")"
	[ -n "$sha" ] || { echo "render: no checksum for $file" >&2; exit 1; }
	expr="$expr;s/@SHA_$tag@/$sha/g"
done
sed "$expr" "$here/subflat.rb.tmpl"
