#!/bin/sh
# Run from the repository root. Verification is also used on draft downloads.
set -eu
export LC_ALL=C
die() { echo "$*" >&2; exit 1; }
[ "$#" = 3 ] || die "usage: package.sh build|verify TAG DIRECTORY"
mode=$1 tag=$2 dir=$3
case "$mode" in build|verify) ;; *) die "unknown mode";; esac
case "$tag" in *[!0-9A-Za-z.+-]*) die "unsafe tag";; esac
echo "$tag" | grep -Eq '^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-preview\.(0|[1-9][0-9]*))?$' || die "invalid release tag"
if [ "$mode" = build ]; then
    mkdir "$dir"
fi
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
hash() {
    if command -v sha256sum >/dev/null; then sha256sum "$1"; else shasum -a 256 "$1"; fi
}
for os in linux darwin; do
    for arch in amd64 arm64; do
        name=gateproof_${os}_$arch
        path=$dir/$name
        if [ "$mode" = build ]; then
            GOOS=$os GOARCH=$arch CGO_ENABLED=0 go build -trimpath \
                -ldflags "-X main.releaseMarker=GateProofCLI[$tag]" -o "$path" ./cmd/gateproof
        fi
        go version -m "$path" > "$tmp/build"
        for setting in "GOOS=$os" "GOARCH=$arch" CGO_ENABLED=0; do
            grep -q "build[[:space:]]$setting$" "$tmp/build" || die "$name: wrong $setting"
        done
        grep -aFq "GateProofCLI[$tag]" "$path" || die "$name: missing tag"
        (cd "$dir" && hash "$name") >> "$tmp/sums"
    done
done
sed "s/@TAG@/$tag/g" scripts/distribution/install.sh > "$tmp/install.sh"
sh -n "$tmp/install.sh"
if [ "$mode" = build ]; then
    cp "$tmp/sums" "$dir/SHA256SUMS"
    cp "$tmp/install.sh" "$dir/install.sh"
fi
cmp "$tmp/sums" "$dir/SHA256SUMS"
cmp "$tmp/install.sh" "$dir/install.sh"
echo "Verified $tag in $dir"
