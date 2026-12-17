#!/usr/bin/env bash
set -euo pipefail
test "$(uname -s)" = Linux
test "$(id -u)" -ne 0
export PAIRED_TRACK="${PAIRED_TRACK:-s03}"
case "$PAIRED_TRACK" in
  s03) base=3e6eb678376aa702511d396e292667e24fe6f3f6 ;;
  s04) base=343e9c1cea8cb3207697537eabaf666aa8c0d495 ;;
  *) exit 2 ;;
esac
head=${PAIRED_HEAD:-$(git rev-parse HEAD)}
scripts=$PWD/scripts/s03
shared=$PWD/scripts/s02
export PYTHONDONTWRITEBYTECODE=1
cd "$RUNNER_TEMP"
unset S04_LIMIT SPACE
mkdir evidence
printf "%s\n" "$base" "$head" > evidence/revisions
printf "%s\n" "$PAIRED_TRACK" > evidence/track
{ uname -a; lscpu; nproc; if [[ -r /sys/fs/cgroup/cpu.max ]]; then cat /sys/fs/cgroup/cpu.max; fi; df -h .; go version; go env GOARCH GOOS GOAMD64 GOCACHE GOMODCACHE; findmnt -T .; git --version; cc --version; python3 --version; } > evidence/environment
cc -O2 -Wall -Werror "$shared/launch.c" -o launch
cp "$shared/gate.go.in" gate.go
go build -trimpath -o s02gate gate.go
sha256sum s02gate >>evidence/environment
export PATH="$PWD:$PATH"
python3 "$shared/fixtures.py" fixtures
for side in A B; do
  rev=$base
  if [[ $side == B ]]; then rev=$head; fi
  mkdir "$rev/internal/s03probe"
  for state in on off; do
    out="$PWD/evidence/$side-$state"
    python3 "$scripts/overlay.py" "$PWD/$rev" "$out" "$state" "$PAIRED_TRACK" "$side"
    (cd "$rev" && go test -c -tags integration -overlay="$out/overlay.json" -o "$RUNNER_TEMP/$side-$state" ./internal/source)
  done
done
printf "%q " "PAIRED_TRACK=$PAIRED_TRACK" "$scripts/run.sh" "$@" > evidence/command
printf "\n" >> evidence/command
python3 -u "$scripts/measure.py" "$@" | tee evidence/run.log
