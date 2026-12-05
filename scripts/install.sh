#!/bin/sh
# Installs subflat on macOS or Linux.
# curl -fsSL https://raw.githubusercontent.com/Mathi031/subflat/main/scripts/install.sh | sh
# Environment:
#   SUBFLAT_VERSION     a release without leading v (default: latest)
#   SUBFLAT_INSTALL_DIR where to put the binary (default: $HOME/.local/bin; no sudo)
# The binary is checked against the release's checksums.txt before install.
set -eu

repo="Mathi031/subflat"
dir="${SUBFLAT_INSTALL_DIR:-$HOME/.local/bin}"

die() { echo "install: $*" >&2; exit 1; }

case "$(uname -s)" in
	Darwin) os=darwin ;;
	Linux) os=linux ;;
	*) die "unsupported system '$(uname -s)'; on Windows use scripts/install.ps1" ;;
esac
case "$(uname -m)" in
	x86_64 | amd64) arch=amd64 ;;
	arm64 | aarch64) arch=arm64 ;;
	*) die "unsupported architecture '$(uname -m)' (supported: amd64, arm64)" ;;
esac
command -v curl >/dev/null 2>&1 || die "curl is required"
if command -v sha256sum >/dev/null 2>&1; then
	sum() { sha256sum "$1" | cut -d ' ' -f 1; }
elif command -v shasum >/dev/null 2>&1; then
	sum() { shasum -a 256 "$1" | cut -d ' ' -f 1; }
else
	die "sha256sum or shasum is required"
fi

version="${SUBFLAT_VERSION:-}"
if [ -z "$version" ]; then
	url="$(curl -fsSL -o /dev/null -w '%{url_effective}' "https://github.com/$repo/releases/latest")" ||
		die "could not find the latest release"
	version="${url##*/v}"
fi
version="${version#v}"
case "$version" in
	[0-9]*) ;;
	*) die "'$version' is not a release version" ;;
esac

file="subflat-${os}-${arch}"
base="https://github.com/$repo/releases/download/v$version"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

echo "Downloading subflat $version for $os/$arch"
curl -fsSL -o "$tmp/$file" "$base/$file" || die "could not download $base/$file"
curl -fsSL -o "$tmp/checksums.txt" "$base/checksums.txt" || die "could not download checksums.txt"

want="$(awk -v f="$file" '$2 == f || $2 == "*" f { print $1 }' "$tmp/checksums.txt")"
[ -n "$want" ] || die "checksums.txt has no entry for $file"
[ "$(sum "$tmp/$file")" = "$want" ] || die "checksum mismatch for $file; nothing was installed"

mkdir -p "$dir"
cp "$tmp/$file" "$dir/subflat.new"
chmod 755 "$dir/subflat.new"
mv -f "$dir/subflat.new" "$dir/subflat"

echo "Installed in $dir:"
"$dir/subflat" --version
case ":$PATH:" in
	*":$dir:"*) ;;
	*) echo "Add it to your PATH: export PATH=\"$dir:\$PATH\"" ;;
esac
