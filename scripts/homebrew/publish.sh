#!/bin/sh
# Renders Formula/subflat.rb from a GitHub release and prints next steps for the tap.
#   scripts/homebrew/publish.sh v1.3.0
set -eu
tag="${1:?usage: publish.sh v1.3.0}"
version="${tag#v}"
repo="Mathi031/subflat"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

gh release download "$tag" -R "$repo" -p checksums.txt -D "$tmp"
"$(dirname "$0")/render.sh" "$version" "$tmp/checksums.txt" > Formula/subflat.rb
echo "Wrote Formula/subflat.rb for $version"
echo "Copy it to Mathi031/homebrew-tap (Formula/subflat.rb) and push."
