# S03 Linux acceptance

The S03 paired measurements workflow uses the exact candidate commit from the
pull request or manual workflow dispatch. Each matrix job exports archived
S02 and the candidate with `git archive`.

To reproduce one job on unprivileged Linux with the pinned Go toolchain,
Python, GCC and Git available, create an empty scratch directory and run from
the candidate checkout:

```bash
export RUNNER_TEMP="$(mktemp -d)"
for rev in 3e6eb678376aa702511d396e292667e24fe6f3f6 "$(git rev-parse HEAD)"; do
  mkdir "$RUNNER_TEMP/$rev"
  git archive "$rev" | tar -x -C "$RUNNER_TEMP/$rev"
done
bash scripts/s03/run.sh local monorepo cold
```

The first argument selects `local` or `git`. The second selects
`many-small`, `few-large`, `monorepo` or `sweeps`. The third selects
`cold` or `warm`, with cold runs for sweeps. The subprocess Go build and
module caches start empty for each member of each pair. A warm run first
executes the identical program against the same job-specific caches and
excludes that priming run from timing. Assessment dependencies are entirely
synthetic and the fixture module has no network dependencies. The fixture
Git server runs over loopback TLS. The compilation caches used during harness
setup sit outside measured storage.

Each pair is collected on one machine in alternating order. Separate disk
runs combine 10 ms job directory samples and lifecycle samples after snapshot
and workspace creation and before disposal. The raw samples include timed
and disk runs, probe comparison runs, peak RSS and event intervals. The
request interval includes source capture and cleanup. Phase durations sum the
individual intervals, which can overlap. Native workspace bytes are recorded
through workspace creation, with internal spans identifying those copies.
Logical scratch size is recorded separately and added to total logical writes.

Artifacts under `$RUNNER_TEMP/evidence` contain the full SHAs, tool and
machine information, exact fixture and subset manifests, config inputs,
probe overlays, samples, comparison ceilings and failures. The scoped Local
revision is independently derived from the exact selected names and bytes.
The parent enumeration probes still allow looking at the sibling name when
enumerating the root. The trace check rejects opening the sibling directory
or its files and rejects every staged path absent from the expected manifest.

## S04 Linux acceptance

The workflow uses archived S03
(`343e9c1cea8cb3207697537eabaf666aa8c0d495`) for A and the exact
implementation commit for B. To run one S04 cell from the candidate
checkout on unprivileged Linux:

```bash
export RUNNER_TEMP="$(mktemp -d)"
export PAIRED_TRACK=s04
for rev in 343e9c1cea8cb3207697537eabaf666aa8c0d495 "$(git rev-parse HEAD)"; do
  mkdir "$RUNNER_TEMP/$rev"
  git archive "$rev" | tar -x -C "$RUNNER_TEMP/$rev"
done
bash scripts/s03/run.sh local many-small warm
```

Run `local` and `git` with `many-small`, `few-large` and
`monorepo`, each with `cold` and `warm`. The two sides of the
monorepo cell use the same source scope. Each cell compares one and two
workers on the same runner. The warm Local many-small cell also compares
the candidate with ample storage and with a 160 MiB injected ceiling and
two workers. The constrained comparison requires progress through one
working tree and records throughput loss. Run `local sweeps cold` for
the paired memory checks on the archived byte and file-count fixtures.

For S04, peak working trees start at physical creation and end after
removal. The captured snapshot and persistent CLI caches are outside
that count. The disk samples include the snapshot, temporary Git objects
and command data under the private work root. Command scratch is also
sampled separately at removal. Persistent Go caches use
separate per-run roots, with allocated deltas reported from just before
the measured request. Logical totals include the bytes written for plan
additions and reconstruction. Request and phase intervals come from
the product path, with scenario dispatch and storage admission recorded
as separate queue phases and summed for the queue threshold.

`pairs.jsonl` contains normalized results, phase intervals and the
10 ms process-tree RSS and disk sample series. `summary.jsonl` gives
the reference statistic, candidate statistic, paired deltas, threshold
and pass status for each checked metric. `failures.json` lists breached
thresholds. `sweeps.json` separates fixed-count byte sweeps from the
file-count sweep. The manual workflow's `s03` input replays the
archived S02-to-S03 comparison.
