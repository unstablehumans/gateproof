# S03 Linux acceptance

The S03 paired measurements workflow uses the exact candidate commit from the
push, pull request or manual workflow dispatch. Each matrix job exports archived
S02 and the candidate with `git archive`. The pull request and push runs can
produce independent evidence for the same SHA.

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
