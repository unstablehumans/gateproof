"""Pure checks for S03 measurement evidence."""

import hashlib
import statistics
import struct


def expected_local_id(files):
    digest = hashlib.sha256()
    for name, contents in sorted(files.items()):
        for value in (name.encode(), contents):
            digest.update(struct.pack(">Q", len(value)))
            digest.update(value)
    return digest.hexdigest()


def project_bytes(writes):
    # All workspace allocations, including native copies, emit create.
    return writes.get("snapshot", 0) + writes.get("create", 0) + writes.get("addition", 0)


def compare(reference, candidate, factor, allowance, *, peak=False):
    summarize = max if peak else statistics.median
    baseline = summarize(reference)
    observed = summarize(candidate)
    ceiling = factor * baseline + allowance
    return [baseline, observed, [b - a for a, b in zip(reference, candidate)], ceiling, observed <= ceiling]


def check_local_pruning(events):
    siblings = [
        e["Path"] for e in events
        if e["Kind"] in ("local_file", "local_directory") and e["Path"].split("/")[0] == "sibling"
    ]
    assert not siblings, siblings


def workspace_writes(events, *, instrumented=True):
    if not instrumented:
        # The plain sweep driver times its copy but has no Manager probes.
        assert not any(e["Kind"] in ("create", "release") for e in events)
        return None, None
    created = [e for e in events if e["Kind"] == "create"]
    copies = {e["Path"]: e["Bytes"] for e in created}
    discarded = [e["Path"] for e in events if e["Kind"] == "release"]
    native = [e["Path"] for e in events if e["Kind"] in ("internal", "restore")]
    assert len(copies) == len(created) and sorted(copies) == sorted(discarded)
    assert len(set(native)) == len(native) and set(native) <= copies.keys()
    native_bytes = sum(copies[name] for name in native)
    return sum(copies.values()) - native_bytes, native_bytes


def live_trees(events, *, include_snapshot):
    beginnings = {"create"}
    endings = {"release"}
    if include_snapshot:
        beginnings.add("snapshot_live")
        endings.add("snapshot_release")
    created, removed = {}, {}
    for event in events:
        kind, path = event["Kind"], event["Path"]
        if kind in beginnings:
            assert path not in created, path
            created[path] = event["Start"]
        if kind in endings:
            assert path not in removed, path
            removed[path] = event["End"]
    assert created.keys() == removed.keys(), (created.keys(), removed.keys())
    points = []
    for path, start in created.items():
        end = removed[path]
        assert start < end, (path, start, end)
        points.extend([(start, 1), (end, -1)])
    peak = live = 0
    for _, delta in sorted(points):
        live += delta
        peak = max(peak, live)
    return peak


def check_pair_fixture(events, selected):
    staged = [event for event in events if event["Kind"] == "snapshot"]
    assert len(staged) == len(selected)
    actual = {event["Path"]: {"size": event["Bytes"], "sha256": event["SHA256"]}
              for event in staged}
    assert actual == selected, "captured paths, sizes or hashes differ from the selected fixture"


def check_spans(events, *, workers, constrained):
    scenarios = [event for event in events if event["Kind"] == "scenario"]
    validations = [event for event in events if event["Kind"] == "validation"]
    assert len(scenarios) == len(validations) == 2

    def overlaps(spans):
        return max(span["Start"] for span in spans) < min(span["End"] for span in spans)

    if constrained:
        assert not overlaps(validations), "validation ran simultaneously under the one-slot disk cap"
    else:
        assert overlaps(scenarios) == (workers == 2), "unexpected scenario concurrency"


def compare_s04(reference, candidate, *, slots):
    """Use one baseline-relative threshold per measured phase and resource."""
    assert len(reference) == len(candidate) == 6
    phases = reference[0]["times"].keys() - {"scenario", "verify", "internal", "lease_wait"}
    core = {"request", "capture", "queue", "create", "validation", "gate", "cleanup"}
    assert core <= phases, core - phases
    limits = {phase: (1.5, 100, False) for phase in phases}
    limits["request"] = (1.25, 250, False)
    limits["peak"] = (1, 0, True)
    limits["project_bytes"] = (1, 0, True)
    limits["peak_rss"] = (1.25, 16 << 20, True)

    def values(samples, key):
        return [s[key] if key in s else s["times"][key] for s in samples]

    summary = {}
    for key, (factor, allowance, peak) in sorted(limits.items()):
        measure = compare(values(reference, key), values(candidate, key), factor, allowance, peak=peak)
        if key == "peak":
            measure[3] = min(measure[3], slots)
            measure[4] = measure[1] <= measure[3]
        summary[key] = measure
    return summary
