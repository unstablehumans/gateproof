#!/bin/sh
# Run from the repository root.
set -eu
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
pkg=scripts/distribution/package.sh
tag=v0.1.1-preview.1
sh "$pkg" build "$tag" "$dir/out"
sh "$pkg" verify "$tag" "$dir/out"
reject() {
    if sh "$pkg" verify "$1" "$dir/out" >/dev/null 2>/dev/null; then
        echo "accepted invalid release" >&2
        exit 1
    fi
}
# A different tag must fail even when the installer matches the requested tag.
reject v1.0.0
sh "$pkg" build "${tag}0" "$dir/long"
cp "$dir/out/install.sh" "$dir/long/install.sh"
if sh "$pkg" verify "$tag" "$dir/long" >/dev/null 2>&1; then
    echo "accepted a prefix of the embedded tag" >&2
    exit 1
fi
cp "$dir/out/gateproof_linux_arm64" "$dir/out/gateproof_linux_amd64"
reject "$tag"
rm "$dir/out/gateproof_linux_amd64"
reject "$tag"
