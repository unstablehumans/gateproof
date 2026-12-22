#!/bin/sh
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export HOME="$tmp/home with spaces" TMPDIR="$tmp"
bin=$tmp/bin
dest=$HOME/.local/bin/gateproof
mkdir "$bin"
for cmd in awk chmod mkdir mktemp mv rm uname; do ln -s "$(command -v "$cmd")" "$bin/$cmd"; done
# Fake only the network and platform. Hash and install real bytes.
rm "$bin/uname"
cat > "$bin/uname" <<'STUB'
#!/bin/sh
case "$1" in -s) echo "$SYSTEM";; -m) echo "$CPU";; esac
STUB
cat > "$bin/curl" <<'STUB'
#!/bin/sh
set -eu
[ "$1" = -q ] || exit 10
while [ "$1" != -o ]; do shift; done
out=$2
case "$3" in
    https://github.com/unstablehumans/gateproof/releases/download/v0.1.1-preview.1/*) ;;
    *) exit 9;;
esac
case "$3" in
    */SHA256SUMS)
        case "$FAIL" in
            missing) echo "missing" > "$out";;
            duplicate) printf '%s  %s\n%s  %s\n' "$HASH" "$NAME" "$HASH" "$NAME" > "$out";;
            malformed) echo "bad  $NAME" > "$out";;
            *) echo "$HASH  $NAME" > "$out";;
        esac;;
    */"$NAME")
        case "$FAIL" in
            interrupt) kill -TERM "$PPID";;
            http) exit 22;;
            truncated) printf half > "$out";;
            *) printf complete > "$out";;
        esac;;
    *) exit 8;;
esac
STUB
chmod +x "$bin/curl" "$bin/uname"
sed 's/@TAG@/v0.1.1-preview.1/g' scripts/distribution/install.sh > "$tmp/install"
export SYSTEM CPU NAME HASH FAIL=
if command -v sha256sum >/dev/null; then
    ln -s "$(command -v sha256sum)" "$bin/sha256sum"
    HASH=$(printf complete | sha256sum | awk '{print $1}')
else
    HASH=$(printf complete | shasum -a 256 | awk '{print $1}')
fi
if command -v shasum >/dev/null; then ln -s "$(command -v shasum)" "$bin/shasum"; fi
run() { PATH="$bin" /bin/sh "$tmp/install"; }
reject() {
    if run > "$tmp/out" 2>&1; then echo "accepted $FAIL" >&2; exit 1; fi
    [ -s "$tmp/out" ]
    [ "$(cat "$dest")" = old ]
    [ "$(ls -A "$HOME/.local/bin")" = gateproof ]
}
for SYSTEM in Linux Darwin; do
    for CPU in x86_64 amd64 aarch64 arm64; do
        case "$SYSTEM" in Linux) os=linux;; Darwin) os=darwin;; esac
        case "$CPU" in x86_64|amd64) arch=amd64;; *) arch=arm64;; esac
        NAME=gateproof_${os}_$arch
        run > "$tmp/out"
        grep -q PATH "$tmp/out"
        [ -x "$dest" ] && [ "$(cat "$dest")" = complete ] || exit 1
    done
    if [ -e "$bin/shasum" ]; then rm -f "$bin/sha256sum"; fi
done
printf old > "$dest"
for FAIL in missing malformed duplicate http truncated interrupt; do reject; done
FAIL=
CPU=i386 reject
SYSTEM=Windows reject
mv "$dest" "$tmp/old"
ln -s "$tmp/old" "$dest"
reject
rm "$dest"
mv "$tmp/old" "$dest"
rm "$bin/mv"
printf '#!/bin/sh\necho "write failed" >&2\nexit 1\n' > "$bin/mv"
chmod +x "$bin/mv"
reject
rm "$bin/curl"
reject
echo "Installer tests passed"
