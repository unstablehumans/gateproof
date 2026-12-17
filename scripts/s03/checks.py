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
    return writes.get("snapshot", 0) + writes.get("create", 0)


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
    native = [e["Path"] for e in events if e["Kind"] == "internal"]
    assert len(copies) == len(created) and sorted(copies) == sorted(discarded)
    assert len(set(native)) == len(native) and set(native) <= copies.keys()
    native_bytes = sum(copies[name] for name in native)
    return sum(copies.values()) - native_bytes, native_bytes
