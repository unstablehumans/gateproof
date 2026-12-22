#!/bin/sh
set -eu
export LC_ALL=C
die() { echo "GateProof: $*" >&2; exit 1; }
tag='@TAG@'
base=https://github.com/unstablehumans/gateproof/releases/download/$tag
for cmd in uname curl mkdir mktemp awk rm chmod mv; do
    command -v "$cmd" >/dev/null || die "install $cmd and retry"
done
if command -v sha256sum >/dev/null; then
    hash() { sha256sum < "$1"; }
elif command -v shasum >/dev/null; then
    hash() { shasum -a 256 < "$1"; }
else
    die "install sha256sum or shasum and retry"
fi
case "$(uname -s)" in
    Linux) os=linux;;
    Darwin) os=darwin;;
    *) die "use Linux or macOS";;
esac
case "$(uname -m)" in
    amd64|x86_64) arch=amd64;;
    arm64|aarch64) arch=arm64;;
    *) die "use an amd64 or arm64 host";;
esac
case "${HOME:-}" in /*) ;; *) die "set HOME to an absolute path";; esac
dir=$HOME/.local/bin
dest=$dir/gateproof
safe() {
    [ ! -L "$dest" ] && { [ ! -e "$dest" ] || [ -f "$dest" ]; } ||
        die "refusing to overwrite link or non-file at $dest"
}
umask 077
mkdir -p "$dir" || die "check permissions on $dir"
safe
tmp=$(mktemp -d "$dir/.gateproof.XXXXXXXX")
trap 'rm -rf "$tmp"' EXIT
trap 'die "installation interrupted"' HUP INT TERM
download() {
    curl -q -fsSL --proto '=https' --proto-redir '=https' --max-time 180 \
        -o "$tmp/$1" "$base/$1" || die "cannot download $1 for $tag. Check connectivity and release availability"
}
asset=gateproof_${os}_$arch
download SHA256SUMS
expected=$(awk -v name="$asset" '
    $2 == name { count++; digest=$1; if (NF != 2) bad=1 }
    END {
        if (count != 1 || bad || length(digest) != 64 || digest ~ /[^0-9a-fA-F]/) exit 1
        print tolower(digest)
    }' "$tmp/SHA256SUMS") || die "invalid SHA256SUMS entry for $asset"
download "$asset"
actual=$(hash "$tmp/$asset") || die "cannot compute SHA-256"
[ "${actual%% *}" = "$expected" ] || die "SHA-256 mismatch for $asset. Check the release before retrying"
chmod 755 "$tmp/$asset"
safe
mv -f "$tmp/$asset" "$dest"
printf 'Installed GateProof %s at %s\n' "$tag" "$dest"
case ":$PATH:" in
    *":$dir:"*) ;;
    *) echo 'Add to this shell with export PATH="$HOME/.local/bin:$PATH"';;
esac
echo 'Verify with "$HOME/.local/bin/gateproof" version'
