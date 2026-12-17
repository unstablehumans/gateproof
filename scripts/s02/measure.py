"""One Linux runner owns every AB/BA pair and both worker counts in a cell."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import statistics
import subprocess
import sys
import tempfile
import time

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
out = Path("evidence")
rows = []
issues = []
median = statistics.median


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
        proc = subprocess.Popen(["./launch", "./" + binary, "-test.run=^TestPair$"], env=env, stdout=log)
        rss = blocks = 0
        while True:
            pid, status = os.waitpid(proc.pid, os.WNOHANG)
            if pid:
                proc.returncode = os.waitstatus_to_exitcode(status)
                break
            tick = time.monotonic()
            rss = max(rss, process_tree(proc.pid))
            if env.get("SPACE"):
                blocks = max(blocks, disk(env["WORK"]))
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
    assert normalized['revision'] == manifest[provider + '_revision']
    assert not list(Path(env["WORK"]).iterdir()), "leaked private storage"
    times = {}
    points = []
    writes = {}
    for e in events:
        k = e['Kind']
        if k == 'disk':
            blocks = max(blocks, e['Bytes'])
            continue
        if k in ('create', 'scratch', 'snapshot'):
            writes[k] = writes.get(k, 0) + e['Bytes']
        if k == 'create':
            points.append((e['Start'], 1))
        if k == 'release':
            points.append((e['End'], -1))
        if k not in ('snapshot', 'scratch'):
            times[k] = times.get(k, 0) + (e['End']-e['Start']) / 1e6
    peak = live = 0
    for _, delta in sorted(points):
        live += delta
        peak = max(peak, live)
    assert live == 0
    if binary.endswith('-on'):
        if binary.startswith('B'):
            assert writes['snapshot'] == manifest['selected_bytes']
            assert writes.get('scratch',0) == (manifest['expansion_bytes'] - manifest['selected_bytes'] if provider=='git' else 0)
        if env['MODE']=='scan':
            spans = [e for e in events if e['Kind']=='scenario']
            assert len(spans)==2 and len([e for e in events if e['Kind']=='validation'])==2
            assert (max(e['Start'] for e in spans)<min(e['End'] for e in spans)) == (env['WORKERS']=='2')
            assert all(g['successful'] and not g['findings'] for g in normalized['baseline'])
            assert all(s['verdict']=='MISSED' and not s['evidence'] and all(g['successful'] and not g['findings'] for g in s['gates']) for s in normalized['scenarios'])
            assert [s['id'] for s in normalized['scenarios']] == ['REL-001','REL-002']
    return dict(result=normalized, events=events, times=times, peak=peak, writes=writes,
                parent=maxrss*1024, parent_only=parent_hwm, tools=tools_hwm, tree=rss, disk=blocks,
                read_blocks=read_blocks, written_blocks=written_blocks,
                cache=disk(env['GOCACHE'])+disk(env['GOMODCACHE']))


def run(side, mode, workers, cache, pair, space=False, parity=False):
    with tempfile.TemporaryDirectory(dir=os.getcwd()) as tmp:
        root = Path(tmp)
        for part in ('work', 'build', 'mod'):
            (root/part).mkdir()
        env = dict(os.environ, WORK=str(root/'work'), TMPDIR=str(root/'work'),
                   GOCACHE=str(root/'build'), GOMODCACHE=str(root/'mod'), GOPROXY='off',
                   TLS_ADDRESS=address, PROVIDER=provider, MODE=mode, WORKERS=str(workers))
        if space:
            env['SPACE']='1'
        binary = side + ('-off' if parity else '-on')
        if cache=='warm':
            execute(binary,env)
        r = execute(binary,env)
        r.update(side=side, shape=current, mode=mode, workers=workers, cache_state=cache,
                 pair=pair, space=space, parity=parity, provider=provider)
        with (out/'pairs.jsonl').open('a') as f:
            print(json.dumps(r),file=f)
        return r


def record(key, value, ceiling):
    print(key, value, 'limit', ceiling)
    if value > ceiling:
        issues.append([key,value,ceiling])


def cell(mode, workers, cache):
    name=f'{current}/{mode}/{workers}/{cache}'
    print(name)
    pairs=[]
    for i in range(6):
        pair={s:run(s,mode,workers,cache,i) for s in ('AB' if i%2==0 else 'BA')}
        a,b=pair['A'],pair['B']
        assert a['result']==b['result']
        assert sorted(e['Bytes'] for e in a['events'] if e['Kind']=='create')==sorted(e['Bytes'] for e in b['events'] if e['Kind']=='create')
        assert a['writes'].get('create')==b['writes'].get('create')
        pairs.append(pair)
    for side in 'AB':
        space=run(side,mode,workers,cache,6,space=True)
        assert space['result']==pairs[0][side]['result']
        if mode=='scan':
            plain=run(side,mode,workers,cache,7,parity=True)
            assert plain['result']==pairs[0][side]['result']
    record(name+'/copies',max(p['B']['peak'] for p in pairs),max(p['A']['peak'] for p in pairs))
    summary={}
    for k in [*pairs[0]['A']['times'],'parent','parent_only','tools','tree','cache']:
        def get(r):
            return r[k] if k in r else r['times'][k]
        x,y=[[get(p[s]) for p in pairs] for s in 'AB']
        ref=median(x)
        limit=1.25*ref+250 if k=='request' else 1.5*ref+100
        summary[k]=[ref,median(y),[b-a for a,b in zip(x,y)]]
        if k in pairs[0]['A']['times']:
            summary[k].append(limit)
            record(name+'/'+k,median(y),limit)
    with (out/'summary.jsonl').open('a') as f:
        print(json.dumps([name,summary]),file=f)
    if mode=='scan':
        for side in 'AB':
            sample=pairs[0][side]
            counts={k: sum(e['Kind']==k for e in sample['events']) for k in ('create','internal','release')}
            assert counts['internal']>0 and counts['create']==counts['release']
            print('evidence',name,side,counts,sample['writes'],'peak',sample['peak'])
        print('medians',name,json.dumps({k: v[:2] for k,v in summary.items()}))
    return summary


sweeps={}
for current in ([f'bytes-{n}' for n in ('128k','1m','2m')]+[f'metadata-{n}' for n in (64,256,1024)] if shape=='sweeps' else [shape]):
    fixture=Path('fixtures',current).resolve()
    os.environ['FIXTURE']=str(fixture)
    manifest=json.loads((fixture/'manifest.json').read_text())
    shutil.copy(fixture/'manifest.json',out/(current+'.json'))
    for filename in ('info-refs','git-upload-pack'):
        assert checksum(fixture/filename)==manifest[filename.replace('-','_')+'_sha256']
    for filename,meta in manifest['files'].items():
        assert checksum(fixture/'checkout'/filename)==meta['sha256']
    server=subprocess.Popen(['./A-on','-test.run=^TestServePairs$'],stdin=subprocess.PIPE,stdout=subprocess.PIPE,text=True)
    try:
        address=server.stdout.readline().strip()
        if shape=='sweeps':
            for mode in ('capture','copy','verify','internal'):
                sweeps[current,mode]=cell(mode,1,'cold')['parent']
        else:
            for cache in [cache_group]:
                serial=cell('scan',1,cache)['request']
                parallel=cell('scan',2,cache)['request']
                record(cache+'/inverse_speedup',parallel[1]/serial[1],parallel[0]/serial[0]/.8)
    finally:
        server.stdin.close()
        server.wait()
if sweeps:
    for mode in ('capture','copy','verify','internal'):
        a,b,_=sweeps['bytes-128k',mode]
        delta=sweeps['bytes-2m',mode][0]-a
        limit=min(8<<20,delta/2) if delta>8<<20 else 8<<20
        for size in ('1m','2m'):
            record(mode+'/'+size,sweeps['bytes-'+size,mode][1]-b,limit)
(out/'failures.json').write_text(json.dumps(issues))
if issues:
    sys.exit(str(issues))
