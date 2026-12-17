#!/usr/bin/env bash
set -euo pipefail
test "$(id -u)" -ne 0
base=0454013832e0a1a9b9b9dee4a0fba3d3bdf63e84
head=$(git rev-parse HEAD)
scripts=$PWD/scripts/s02
cd "$RUNNER_TEMP"
mkdir evidence
printf "%s\n" "$base" "$head" > evidence/revisions
{ uname -a; lscpu; nproc; if [[ -r /sys/fs/cgroup/cpu.max ]]; then cat /sys/fs/cgroup/cpu.max; fi; df -h .; go version; go env GOARCH GOOS GOAMD64; python3 --version; } > evidence/environment
cc -O2 -Wall -Werror "$scripts/launch.c" -o launch
cp "$scripts/gate.go.in" gate.go
go build -trimpath -o s02gate gate.go
sha256sum s02gate >>evidence/environment
export PATH="$PWD:$PATH"
python3 "$scripts/fixtures.py" fixtures
for side in A B; do
  rev=$base
  if [[ $side == B ]]; then rev=$head; fi
  mkdir "$rev/internal/s02probe"
  for state in on off; do
    out="$PWD/evidence/$side-$state"
    python3 "$scripts/overlay.py" "$PWD/$rev" "$out" "$side" "$state"
    (cd "$rev" && go test -c -tags integration -overlay="$out/overlay.json" -o "$RUNNER_TEMP/$side-$state" ./internal/source)
  done
done
python3 -u "$scripts/measure.py" "$@"
