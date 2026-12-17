"""One Linux runner owns every AB/BA pair and both worker counts in a cell."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import signal
import subprocess
from statistics import median
import sys
import tempfile
import time

from checks import (check_local_pruning, check_pair_fixture, check_spans, compare, compare_s04,
                    expected_local_id, live_trees, project_bytes, workspace_writes)

def checksum(path):
    digest = hashlib.sha256()
    with path.open('rb') as f:
        while block := f.read(65536):
            digest.update(block)
    return digest.hexdigest()


def process_tree(pid):
    total = 0
    queue = {pid}
    visited = set()
    while queue:
        child = queue.pop()
        visited.add(child)
        try:
            root = Path('/proc',str(child))
            if child != pid:
                total += int((root/'statm').read_text().split()[1]) * os.sysconf('SC_PAGE_SIZE')
            for task in (root/'task').iterdir():
                queue.update(int(c) for c in (task/'children').read_text().split() if int(c) not in visited)
        except (ProcessLookupError,FileNotFoundError):
            continue
    return total

provider, shape, cache_group = sys.argv[1:]
s04 = os.environ.get("PAIRED_TRACK") == "s04"
out = Path("evidence")
issues = []


def disk(root):
    seen = set()
    total = 0
    for parent, directories, files in os.walk(root):
        for name in directories + files:
            try:
                st = os.lstat(os.path.join(parent, name))
            except FileNotFoundError:
                continue
            key = st.st_dev, st.st_ino
            if key not in seen:
                total += st.st_blocks * 512
                seen.add(key)
    return total


def execute(binary, env):
    with tempfile.TemporaryFile() as log:
        proc = subprocess.Popen(["./launch", "./" + binary, "-test.run=^TestPair$", "-test.timeout=5m"],
                                env=env, stdout=log, stderr=subprocess.STDOUT, start_new_session=True)
        started = time.monotonic()
        rss = blocks = 0
        samples = []
        space = bool(env.get("SPACE"))
        while True:
            pid, status = os.waitpid(proc.pid, os.WNOHANG)
            if pid:
                proc.returncode = os.waitstatus_to_exitcode(status)
                break
            tick = time.monotonic()
            if tick - started >= 310:
                os.killpg(proc.pid, signal.SIGKILL)
                proc.wait()
                raise RuntimeError(f"{binary} exceeded the process watchdog")
            current_rss = process_tree(proc.pid)
            current_disk = None
            if space:
                current_disk = disk(env["WORK"] if s04 else env["JOB_STORAGE"])
                blocks = max(blocks, current_disk)
            if s04:
                samples.append([round((tick - started) * 1000, 3), current_rss, current_disk])
            rss = max(rss, current_rss)
            time.sleep(max(0, .010 - (time.monotonic() - tick)))
        log.seek(0)
        lines = log.read().decode()
        if proc.returncode:
            raise RuntimeError(lines[:3000])
        result = json.loads(lines.splitlines()[0])
        maxrss, read_blocks, written_blocks = map(int, lines.splitlines()[-1].split())
    result.pop('tool_time')
    parent_hwm = result.pop('parent_hwm')
    tools_hwm = result.pop('tools_hwm')
    events = result.pop('events')
    normalized = json.loads(json.dumps(result), object_hook=lambda obj: {k:v for k,v in obj.items() if k != 'duration'})
    scoped = env.get("CONFIG_FILE") == str(fixture / "scoped.yaml")
    selected = scoped_files if scoped else manifest["files"]
    revision = scoped_local_id if scoped and provider == "local" else manifest[provider + "_revision"]
    assert normalized["revision"] == revision, (normalized["revision"], revision)
    events = events or []
    assert not list(Path(env["WORK"]).iterdir()), "leaked private storage"
    times = {}
    writes = {}
    scratch_disk = 0
    for e in events:
        k = e['Kind']
        if k == 'disk':
            blocks = max(blocks, e['Bytes'])
            continue
        if k == 'command_scratch_disk':
            scratch_disk = max(scratch_disk, e['Bytes'])
            continue
        if k in ('create', 'scratch', 'snapshot', 'snapshot_metadata', 'addition'):
            writes[k] = writes.get(k, 0) + e['Bytes']
        if k not in ('snapshot', 'snapshot_metadata', 'scratch', 'local_file', 'local_directory', 'snapshot_live', 'snapshot_release', 'addition'):
            times[k] = times.get(k, 0) + (e['End']-e['Start']) / 1e6
    peak = live_trees(events, include_snapshot=not s04)
    if s04 and "lease_wait" in times:
        times["queue"] += times["lease_wait"]
    workspace_bytes, native_bytes = workspace_writes(events, instrumented=binary.endswith("-on"))
    if binary.endswith('-on'):
        check_pair_fixture(events, selected)
        assert writes["snapshot"] == sum(meta["size"] for meta in selected.values())
        expected_scratch = manifest["expansion_bytes"] - manifest["selected_bytes"] if provider == "git" else 0
        assert writes.get("scratch", 0) == expected_scratch
        if scoped and provider == "local":
            check_local_pruning(events)
        if env['MODE']=='scan':
            check_spans(events, workers=int(env["WORKERS"]), constrained="S04_LIMIT" in env)
            assert all(g['successful'] and not g['findings'] for g in normalized['baseline'])
            assert all(s['verdict']=='MISSED' and not s['evidence'] and all(g['successful'] and not g['findings'] for g in s['gates']) for s in normalized['scenarios'])
            assert [s['id'] for s in normalized['scenarios']] == ['REL-001','REL-002']
    return dict(result=normalized, events=events, times=times, peak=peak, writes=writes,
                project_bytes=project_bytes(writes), total_logical_bytes=sum(writes.values()),
                workspace_bytes=workspace_bytes,
                native_copy_or_restore_bytes=native_bytes,
                peak_rss=max(rss, parent_hwm, tools_hwm, maxrss * 1024),
                parent=maxrss*1024, parent_only=parent_hwm, tools=tools_hwm, tree=rss, disk=blocks,
                read_blocks=read_blocks, written_blocks=written_blocks,
                samples=samples, peak_command_scratch=scratch_disk, cache=disk(env["GOCACHE"])+disk(env["GOMODCACHE"]))


def run(side, mode, workers, cache, pair, comparison, *, space=False, parity=False):
    with tempfile.TemporaryDirectory(dir=os.getcwd()) as tmp:
        root = Path(tmp)
        for part in ('work', 'build', 'mod'):
            (root/part).mkdir()
        env = dict(os.environ, WORK=str(root/'work'), TMPDIR=str(root/'work'),
                   GOCACHE=str(root/'build'), GOMODCACHE=str(root/'mod'), GOPROXY='off',
                   TLS_ADDRESS=address, PROVIDER=provider, MODE=mode, WORKERS=str(workers),
                   GOSUMDB='off', GOTOOLCHAIN='local', JOB_STORAGE=str(root))
        if comparison == "scope":
            env["CONFIG_FILE"] = str(fixture / ("scoped.yaml" if side == "C" else "unscoped.yaml"))
        if s04 and current == "monorepo":
            env["CONFIG_FILE"] = str(fixture / "scoped.yaml")
        if comparison == "constrained" and side == "C":
            env["S04_LIMIT"] = "1"
        if space:
            env['SPACE']='1'
        binary = ('B' if side == 'C' else side) + ('-off' if parity else '-on')
        if cache == "warm":
            execute(binary, env)
        initial_cache = disk(env["GOCACHE"]) + disk(env["GOMODCACHE"])
        r = execute(binary, env)
        r["cache_delta"] = r["cache"] - initial_cache
        r.update(side=side, shape=current, mode=mode, workers=workers, cache_state=cache,
                 pair=pair, space=space, parity=parity, provider=provider, comparison=comparison)
        with (out/'pairs.jsonl').open('a') as f:
            print(json.dumps(r),file=f)
        return r


def record(key, value, ceiling):
    print(key, value, 'limit', ceiling)
    if value > ceiling:
        issues.append([key,value,ceiling])


def equal_results(reference, candidate, scoped=False):
    a, b = reference["result"].copy(), candidate["result"].copy()
    if scoped:
        a.pop("revision")
        b.pop("revision")
    assert a == b, (a, b)


def cell(mode, workers, cache, comparison="regression", reference_run=None):
    name = f"{current}/{mode}/{workers}/{cache}/{comparison}"
    sides = "BC" if comparison in ("scope", "constrained") else "AB"
    reference, candidate = sides
    scoped = comparison == "scope"
    print(name)
    pairs = []
    summary = {}
    for i in range(6):
        order = sides if i % 2 == 0 else sides[::-1]
        pair = {side: run(side, mode, workers, cache, i, comparison) for side in order}
        a, b = pair[reference], pair[candidate]
        equal_results(a, b, scoped)
        if pairs:
            equal_results(pairs[0][reference], a)
        if scoped:
            equal_results(reference_run, b, True)
            assert a["project_bytes"] > 0
            record(name + "/project_byte_fraction", b["project_bytes"] / a["project_bytes"], .1)
        elif not s04:
            assert sorted(e["Bytes"] for e in a["events"] if e["Kind"] == "create") == sorted(
                e["Bytes"] for e in b["events"] if e["Kind"] == "create"
            )
        pairs.append(pair)

    disk_runs = []
    for side in sides:
        plain = run(side, mode, workers, cache, 0, comparison, parity=True)
        equal_results(pairs[0][side], plain)
    for i in range(6):
        order = sides if i % 2 == 0 else sides[::-1]
        pair = {side: run(side, mode, workers, cache, i, comparison, space=True) for side in order}
        for side in sides:
            equal_results(pairs[i][side], pair[side])
        disk_runs.append(pair)

    def evaluate(key, samples, factor, allowance, *, peak=False):
        result = compare(
            [metric(p[reference], key) for p in samples],
            [metric(p[candidate], key) for p in samples],
            factor, allowance, peak=peak,
        )
        summary[key] = result
        record(name + "/" + key, result[1], result[3])

    if comparison == "constrained":
        ample = [p[reference]["times"]["request"] for p in pairs]
        constrained = [p[candidate]["times"]["request"] for p in pairs]
        summary["request"] = [median(ample), median(constrained),
                              [c - a for a, c in zip(ample, constrained)], None, None]
        evaluate("peak", disk_runs + pairs, 0, 1, peak=True)
        assert all(p[candidate]["peak"] == 1 for p in disk_runs + pairs)
        factor = summary["request"][0] / summary["request"][1]
        summary["throughput_loss_fraction"] = [2_000 / summary["request"][0],
                                                2_000 / summary["request"][1],
                                                1 - factor, None, None]
    elif s04:
        summary.update(compare_s04([p[reference] for p in pairs], [p[candidate] for p in pairs],
                                   slots=workers))
        for key, result in summary.items():
            record(name + "/" + key, result[1], result[3])
        evaluate("disk", disk_runs, 1.25, 16 << 20, peak=True)
        evaluate("disk_run_trees", [{side: dict(p[side], disk_run_trees=p[side]["peak"])
                                    for side in sides} for p in disk_runs], 1, 0, peak=True)
        for p in disk_runs:
            record(name + "/disk_run_slots", p[candidate]["peak"], workers)
    else:
        for key in pairs[0][reference]["times"]:
            factor, allowance = (1.25, 250) if key == "request" else (1.5, 100)
            evaluate(key, pairs, factor, allowance)
        for key in ("peak", "project_bytes", "total_logical_bytes"):
            evaluate(key, pairs, 1, 0, peak=True)
        evaluate("peak_rss", pairs, 1.25, 16 << 20, peak=True)
        evaluate("disk", disk_runs, 1.25, 16 << 20, peak=True)

    if mode == "scan":
        for sample in (p[s] for p in pairs + disk_runs for s in sides):
            counts = {k: sum(e["Kind"] == k for e in sample["events"]) for k in ("create", "internal", "release")}
            # Native preparation and validation use the manager's same copy
            # path. The native span attributes its create event without
            # recording its bytes again.
            if not s04 or sample["side"] == "A":
                assert counts["internal"] > 0
            else:
                assert counts["internal"] == 0 and counts["create"] > 0
                assert sum(e["Kind"] == "lease_wait" for e in sample["events"]) >= 9
                assert any(e["Kind"] == "restore" for e in sample["events"])
            assert counts["create"] == counts["release"]
            copies = [e for e in sample["events"] if e["Kind"] == "create"]
            for span in (e for e in sample["events"] if e["Kind"] in ("internal", "restore")):
                assert any(span["Path"] == e["Path"] and span["Start"] <= e["Start"] <= e["End"] <= span["End"]
                           for e in copies)
    print("summary", name, json.dumps({k: [v[0], v[1], v[3], v[4]] for k, v in summary.items()}))
    with (out / "summary.jsonl").open("a") as f:
        print(json.dumps([name, summary]), file=f)
    return summary, pairs[0][reference]


def metric(sample, key):
    return sample[key] if key in sample else sample["times"][key]


sweeps={}
for current in ([f'bytes-{n}' for n in ('128k','1m','2m')]+[f'metadata-{n}' for n in (64,256,1024)] if shape=='sweeps' else [shape]):
    fixture=Path('fixtures',current).resolve()
    os.environ['FIXTURE']=str(fixture)
    manifest=json.loads((fixture/'manifest.json').read_text())
    shutil.copy(fixture/'manifest.json',out/(current+'.json'))
    for filename in ('info-refs','git-upload-pack'):
        assert checksum(fixture/filename)==manifest[filename.replace('-','_')+'_sha256']
    checkout = fixture / "checkout"
    all_files = {p.relative_to(checkout).as_posix(): p.read_bytes() for p in checkout.rglob("*") if p.is_file()}
    assert set(all_files) == set(manifest["files"])
    for filename, data in all_files.items():
        assert hashlib.sha256(data).hexdigest() == manifest["files"][filename]["sha256"]
    assert expected_local_id(all_files) == manifest["local_revision"]
    if current == "monorepo":
        scoped_data = {name: data for name, data in all_files.items()
                       if name == ".gateproof.yaml" or name.startswith("services/example/")}
        scoped_files = {name: manifest["files"][name] for name in sorted(scoped_data)}
        scoped_local_id = expected_local_id(scoped_data)
        config = all_files[".gateproof.yaml"]
        for filename, content in (
            ("unscoped.yaml", config),
            ("scoped.yaml", config + b"source:\n  include: [services/example, .gateproof.yaml]\n"),
        ):
            (fixture / filename).write_bytes(content)
            (out / filename).write_bytes(content)
        (out / "scoped-manifest.json").write_text(json.dumps({
            "files": scoped_files, "local_revision": scoped_local_id,
            "git_revision": manifest["git_revision"],
        }, sort_keys=True))
    del all_files
    if current == "monorepo":
        del scoped_data
    server=subprocess.Popen(['./A-on','-test.run=^TestServePairs$'],stdin=subprocess.PIPE,stdout=subprocess.PIPE,text=True)
    try:
        address=server.stdout.readline().strip()
        if shape == "sweeps":
            modes = ("scan",) if s04 else ("capture", "copy", "verify", "internal")
            for mode in modes:
                sweeps[current, mode] = cell(mode, 1, "cold")[0]["peak_rss"]
        else:
            serial, serial_ref = cell("scan", 1, cache_group)
            parallel, parallel_ref = cell("scan", 2, cache_group)
            serial_ms, parallel_ms = serial["request"], parallel["request"]
            record(cache_group + "/inverse_speedup",
                   parallel_ms[1] / serial_ms[1], parallel_ms[0] / serial_ms[0] / .8)
            if s04 and provider == "local" and current == "many-small" and cache_group == "warm":
                cell("scan", 2, "warm", "constrained")
            if not s04 and current == "monorepo":
                scoped_serial = cell("scan", 1, cache_group, "scope", serial_ref)[0]["request"]
                scoped_parallel = cell("scan", 2, cache_group, "scope", parallel_ref)[0]["request"]
                print("Scoped speedup", scoped_serial[1] / scoped_parallel[1])
    finally:
        server.stdin.close()
        server.wait()
if sweeps:
    with (out / "sweeps.json").open("w") as f:
        json.dump({f"{shape}/{mode}": result for (shape, mode), result in sweeps.items()}, f)
    for mode in (() if s04 else ("capture", "copy", "verify", "internal")):
        ref = sweeps["bytes-128k", mode][1]
        for size in ("1m", "2m"):
            record(mode + "/" + size, sweeps["bytes-" + size, mode][1] - ref, 8 << 20)
(out/'failures.json').write_text(json.dumps(issues))
if issues:
    sys.exit(str(issues))
