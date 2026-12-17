"""Generate version-specific Go overlays without changing either export."""
import json, sys
from pathlib import Path

here = Path(__file__).resolve().parent
root, out = map(Path, sys.argv[1:3])
instrument = sys.argv[3] == 'on'
track, side = sys.argv[4:] or ("s03", "B")
candidate = track == "s04" and side == "B"
mapping = {}

def put(name, source):
    dest = out / name
    dest.parent.mkdir(parents=True, exist_ok=True)
    dest.write_text(source)
    mapping[str(root / 'internal' / name)] = str(dest)

def edit(name, changes, probe=True):
    text = (root / 'internal' / name).read_text()
    if probe:
        text = text.replace('import (', 'import (\n"github.com/unstablehumans/gateproof/internal/s03probe"', 1)
    for old, new in changes:
        assert text.count(old) == 1, (name, old)
        text = text.replace(old, new)
    put(name, text)

driver = (here / 'driver.go.in').read_text()
if track == 's04':
    # Both sides run the full product path during the selected fixture/sweep.
    begin = driver.index('} else {\n\t\tdone := s03probe.Start("capture")')
    end = driver.index('\n\tif status, err', begin)
    driver = driver[:begin] + '}\n' + driver[end:]
    for package in ("domain", "workspace"):
        driver = driver.replace(f'\n\t"github.com/unstablehumans/gateproof/internal/{package}"', '')
if candidate:
    signature = 'func New(parent string, slots int, limit int64) (*Budget, error) {'
    storage = [
        ('import (', 'import (\n"os"') if '"os"' not in (root / 'internal/storage/budget.go').read_text() else None,
        (signature, signature + '\nif os.Getenv("S04_LIMIT") != "" { limit = 160 << 20 }'),
    ]
    if instrument:
        signature = 'func (b *Budget) Acquire(ctx context.Context, size int64) (*Charge, error) {'
        storage.append((signature, signature + '\ndefer s03probe.Start("lease_wait")()'))
    edit('storage/budget.go', [change for change in storage if change], instrument)
put('source/s03_test.go', driver)
put('s03probe/events.go', (here / 'probe.go.in').read_text())
edit('source/fixture_integration.go', [('import (','import (\n"os"'), ('f.server.Listener.Addr().String()', 'os.Getenv("TLS_ADDRESS")')], False)
if instrument:
    def around(line, kind):
        return line, f'end{kind}:=s03probe.Start("{kind}")\n{line}\nend{kind}()'
    edit('engine/engine.go', [
        around('snapshot, settings, err := assessment.capture(ctx, ports, started)','capture'),
        around('gateResult, runErr := ports.Gates.RunGate(ctx, gate, gateWorkspace)','gate'),
        around('result, err = in.plan.Validate(ctx, w)','validation'),
        ('indices := make(chan int)', 'ready:=s03probe.Now();indices := make(chan int)'),
        ('scenario := inventory[i].Scenario', 'if i<limit{s03probe.Record("queue",s03probe.Now(),0)}else{s03probe.Record("queue",ready,0)};scenario := inventory[i].Scenario'),
        around('run := runScenario(ctx, ports, progress, assessment, inventory[i], target, capture, baselineByGate, halt)','scenario'),
        ('finish := func(state domain.AssessmentState, err error) Result {','finish := func(state domain.AssessmentState, err error) Result {\ndefer s03probe.Start("cleanup")()')])
    anchor = 'copy, err := e.Workspaces.Copy(ctx, r.Workspace)'
    if not candidate:
        edit('execution/native/run.go', [(anchor,'beginNative:=s03probe.Now()\n'+anchor), ('releaseCopy = func(cleanup','s03probe.Track("internal",copy.Root(),beginNative,0)\nreleaseCopy = func(cleanup')])
    anchor = 'base := "workspace-" + rand.Text()'
    finish = 'return w, nil\n}'
    changes = [(anchor,'beginCopy:=s03probe.Now();s03probe.Disk()\n'+anchor),
               (finish,'s03probe.Track("create",w.Root(),beginCopy,logical);s03probe.Disk()\n'+finish)]
    if track == "s04":
        # Instrument the actual removal, before the next request can acquire
        # released capacity. Release can also be called on a spent handle.
        removal = 'err := m.remove(item.path, item.identity)'
        changes.append((removal, 's03probe.Disk();beginRelease:=s03probe.Now()\n' + removal +
                        '\nif err==nil{s03probe.Track("release",item.path,beginRelease,0);s03probe.Disk()}'))
    else:
        release = 'func (m *Manager) Release(ctx context.Context, w *language.Workspace) error {'
        changes.append((release, release + '\ns03probe.Disk();beginRelease:=s03probe.Now();defer func(){s03probe.Track("release",w.Root(),beginRelease,0)}()'))

    changes += [
        ('root, err := w.OpenRoot()', 'var logical int64;root, err := w.OpenRoot()'),
        ('populate(ctx, root, walk)', 'populate(ctx,root,walk,&logical)'),
        ('func populate(ctx context.Context, root *os.Root, walk fileWalk)',
         'func populate(ctx context.Context, root *os.Root, walk fileWalk,logical *int64)'),
        ('var dirs sync.Map', 'var bytesMu sync.Mutex;var dirs sync.Map'),
        ('copyErr := copyInput', 'bytesMu.Lock();*logical+=size;bytesMu.Unlock();copyErr := copyInput'),
    ]
    metadata_size = 'out.offset' if candidate else 'n'
    entry_size = 'size' if candidate else 'n'
    edit('source/stage.go', [
        ('"crypto/sha256"', '"crypto/sha256"\n"fmt"'),
        ('s.entries = append(s.entries, entry{',
         f's03probe.Path("snapshot", name, fmt.Sprintf("%x", h.Sum(nil)), {entry_size});s.entries = append(s.entries, entry{{'),
        ('s.buf = nil', f's03probe.Record("snapshot_metadata",s03probe.Now(),{metadata_size});s03probe.Track("snapshot_live",s.dir,s03probe.Now(),0);s03probe.Disk();s.buf = nil'),
        ('s.closed = true', 's.closed = true;defer func(){s03probe.Track("snapshot_release",s.dir,s03probe.Now(),0)}()'),
    ])
    if track == "s04":
        # A and B stage the same decoded objects even for scoped captures.
        anchor = 'release := sync.OnceValue(func() error {'
        edit('source/git.go', [(anchor, anchor + '\ns03probe.Disk();if stat,e:=scratch.Stat();e==nil{s03probe.Record("scratch",s03probe.Now(),stat.Size())};')])
        anchor = '_, writeErr := f.WriteString(op.Content)'
        edit('mutation/apply.go', [(anchor, 'written, writeErr := f.WriteString(op.Content)\ns03probe.Record("addition",s03probe.Now(),int64(written))')])
    else:
        edit('source/git.go', [
            ('return cleanup(errors.Join(scratch.Close()',
             's03probe.Disk();if stat,e:=scratch.Stat();e==nil{s03probe.Record("scratch",s03probe.Now(),stat.Size())};return cleanup(errors.Join(scratch.Close()'),
        ])
    edit('source/local.go', [
        ('child, err := parent.OpenRoot(base)',
         's03probe.Path("local_directory",name,"",0);child, err := parent.OpenRoot(base)'),
        ('f, err := root.OpenFile(path.Base(name),',
         's03probe.Path("local_file",name,"",0);f, err := root.OpenFile(path.Base(name),'),
    ])
    edit('workspace/manager.go', changes)
    if candidate:
        restore = 'fresh, err := m.allocateCharged(ctx, l.snapshot.WalkIndependent, l.charge)'
        restored = 'if err = fresh.WriteFile(name, data, 0600); err != nil {'
        publish = 'l.publish(fresh)'
        edit('workspace/pool.go', [
            (restore, 'beginRestore:=s03probe.Now()\n' + restore),
            (restored, 's03probe.Record("addition",s03probe.Now(),int64(len(data)))\n' + restored),
            (publish, 's03probe.Track("restore",fresh.Root(),beginRestore,0)\n' + publish),
        ])
    if track == "s04":
        # Disk runs take a command-scratch boundary sample before deletion.
        path = 'execution/native/run.go'
        before = 'removeScratch = func() error {'
        # Fold the sampling into the existing edit on the S03 reference.
        text = Path(mapping.get(str(root / 'internal' / path), root / 'internal' / path)).read_text()
        assert text.count(before) == 1, (path, before)
        if candidate:
            text = text.replace('import (', 'import (\n"github.com/unstablehumans/gateproof/internal/s03probe"', 1)
        put(path, text.replace(before, before + '\ns03probe.Scratch(scratch)'))
    sig = next(line for line in (root / 'internal/workspace/verify.go').read_text().splitlines() if line.startswith('func Verify('))
    edit('workspace/verify.go', [(sig,sig+'\ndefer s03probe.Start("verify")()')])
(out/'overlay.json').write_text(json.dumps({'Replace':mapping}, indent=2))
