"""Generate version-specific Go overlays without changing either export."""
import json, sys
from pathlib import Path

here = Path(__file__).resolve().parent
root, out = map(Path, sys.argv[1:3])
instrument = sys.argv[3] == 'on'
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
    edit('execution/native/run.go', [(anchor,'beginNative:=s03probe.Now()\n'+anchor), ('releaseCopy = func(cleanup','s03probe.Track("internal",copy.Root(),beginNative,0)\nreleaseCopy = func(cleanup')])
    anchor = 'base := "workspace-" + rand.Text()'
    finish = 'return w, nil\n}'
    changes = [(anchor,'beginCopy:=s03probe.Now();s03probe.Disk()\n'+anchor),
               (finish,'s03probe.Track("create",w.Root(),beginCopy,logical);s03probe.Disk()\n'+finish),
               ('func (m *Manager) Release(ctx context.Context, w *language.Workspace) error {','func (m *Manager) Release(ctx context.Context, w *language.Workspace) error {\ns03probe.Disk();beginRelease:=s03probe.Now();defer func(){s03probe.Track("release",w.Root(),beginRelease,0)}()')]

    changes += [
        ('root, err := w.OpenRoot()', 'var logical int64;root, err := w.OpenRoot()'),
        ('populate(ctx, root, walk)', 'populate(ctx,root,walk,&logical)'),
        ('func populate(ctx context.Context, root *os.Root, walk fileWalk)',
         'func populate(ctx context.Context, root *os.Root, walk fileWalk,logical *int64)'),
        ('var dirs sync.Map', 'var bytesMu sync.Mutex;var dirs sync.Map'),
        ('copyErr := copyInput', 'bytesMu.Lock();*logical+=size;bytesMu.Unlock();copyErr := copyInput'),
    ]
    edit('source/stage.go', [
        ('"crypto/sha256"', '"crypto/sha256"\n"fmt"'),
        ('s.entries = append(s.entries, entry{',
         's03probe.Path("snapshot", name, fmt.Sprintf("%x", h.Sum(nil)), n);s.entries = append(s.entries, entry{'),
        ('s.buf = nil', 's03probe.Record("snapshot_metadata",s03probe.Now(),n);s03probe.Track("snapshot_live",s.dir,s03probe.Now(),0);s03probe.Disk();s.buf = nil'),
        ('s.closed = true', 's.closed = true;defer func(){s03probe.Track("snapshot_release",s.dir,s03probe.Now(),0)}()'),
    ])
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
    edit('workspace/manager.go',changes)
    sig = next(line for line in (root / 'internal/workspace/verify.go').read_text().splitlines() if line.startswith('func Verify('))
    edit('workspace/verify.go', [(sig,sig+'\ndefer s03probe.Start("verify")()')])
(out/'overlay.json').write_text(json.dumps({'Replace':mapping}, indent=2))
