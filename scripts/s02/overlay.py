"""Generate version-specific Go overlays without changing either export."""
import json, sys
from pathlib import Path

here = Path(__file__).resolve().parent
root, out = map(Path, sys.argv[1:3])
candidate = sys.argv[3] == 'B'
instrument = sys.argv[4] == 'on'
mapping = {}

def put(name, source):
    dest = out / name
    dest.parent.mkdir(parents=True, exist_ok=True)
    dest.write_text(source)
    mapping[str(root / 'internal' / name)] = str(dest)

def edit(name, changes, probe=True):
    text = (root / 'internal' / name).read_text()
    if probe:
        text = text.replace('import (', 'import (\n"github.com/unstablehumans/gateproof/internal/s02probe"', 1)
    for old, new in changes:
        assert text.count(old) == 1, (name, old)
        text = text.replace(old, new)
    put(name, text)

driver = (here / 'driver.go.in').read_text()
if candidate:
    driver = driver.replace('m.Create(ctx, snap.CopyFiles())', 'm.Allocate(ctx, snap)')
    driver = driver.replace('snap.Files, nil', 'snap, nil')
    start = driver.index('files, err := workspace.Files(ctx, w)')
    end = driver.index('m.Create(ctx, files)', start) + len('m.Create(ctx, files)')
    driver = driver[:start] + 'inner, err := m.Copy(ctx, w)' + driver[end:]
    driver = driver.replace('// CLOSE_SNAPSHOT', 'check(snap.Close())')
put('source/s02_test.go', driver)
put('s02probe/events.go', (here / 'probe.go.in').read_text())
edit('source/fixture_integration.go', [('import (','import (\n"os"'), ('f.server.Listener.Addr().String()', 'os.Getenv("TLS_ADDRESS")')], False)
if instrument:
    def around(line, kind):
        return line, f'end{kind}:=s02probe.Start("{kind}")\n{line}\nend{kind}()'
    edit('engine/engine.go', [
        around('snapshot, settings, err := assessment.capture(ctx, ports, started)','capture'),
        around('gateResult, runErr := ports.Gates.RunGate(ctx, gate, gateWorkspace)','gate'),
        around('result, err = in.plan.Validate(ctx, w)','validation'),
        ('indices := make(chan int)', 'ready:=s02probe.Now();indices := make(chan int)'),
        ('scenario := inventory[i].Scenario', 'if i<limit{s02probe.Record("queue",s02probe.Now(),0)}else{s02probe.Record("queue",ready,0)};scenario := inventory[i].Scenario'),
        around('run := runScenario(ctx, ports, progress, assessment, inventory[i], target, capture, baselineByGate, halt)','scenario'),
        ('finish := func(state domain.AssessmentState, err error) Result {','finish := func(state domain.AssessmentState, err error) Result {\ndefer s02probe.Start("cleanup")()')])
    anchor = 'copy, err := e.Workspaces.Copy(ctx, r.Workspace)' if candidate else 'files, err := workspace.Files(ctx, r.Workspace)'
    edit('execution/native/run.go', [(anchor,'doneCopy:=s02probe.Start("internal")\n'+anchor), ('releaseCopy = func(cleanup','doneCopy()\nreleaseCopy = func(cleanup')])
    anchor = 'base := "workspace-" + rand.Text()' if candidate else 'dir, err := os.MkdirTemp(m.parent, "workspace-")'
    finish = 'return w, nil\n}'
    changes = [(anchor,'beginCopy:=s02probe.Now();s02probe.Disk()\n'+anchor),
               (finish,'s02probe.Record("create",beginCopy,logical);s02probe.Disk()\n'+finish),
               ('func (m *Manager) Release(ctx context.Context, w *language.Workspace) error {','func (m *Manager) Release(ctx context.Context, w *language.Workspace) error {\ns02probe.Disk();defer s02probe.Start("release")()')]
    if candidate:
        changes += [('root, err := w.OpenRoot()', 'var logical int64;root, err := w.OpenRoot()'),
                    ('populate(ctx, root, walk)', 'populate(ctx,root,walk,&logical)'),
                    ('func populate(ctx context.Context, root *os.Root, walk fileWalk)', 'func populate(ctx context.Context, root *os.Root, walk fileWalk,logical *int64)'),
                    ('var dirs sync.Map','var bytesMu sync.Mutex;var dirs sync.Map'), ('copyErr := copyInput', 'bytesMu.Lock();*logical+=size;bytesMu.Unlock();copyErr := copyInput')]
        edit('source/stage.go',[('s.entries = append(s.entries, entry{','s02probe.Record("snapshot",s02probe.Now(),n);s.entries = append(s.entries, entry{'),
                                ('s.buf = nil','s02probe.Disk();s.buf = nil')])
        edit('source/git.go',[('return cleanup(errors.Join(scratch.Close()', 's02probe.Disk();if stat,e:=scratch.Stat();e==nil{s02probe.Record("scratch",s02probe.Now(),stat.Size())};return cleanup(errors.Join(scratch.Close()')])
    else:
        changes += [('_, writeErr := file.Write(files[name])','logical+=int64(len(files[name]));_, writeErr := file.Write(files[name])'),(anchor,'var logical int64;'+anchor)]
    edit('workspace/manager.go',changes)
    sig = next(line for line in (root / 'internal/workspace/verify.go').read_text().splitlines() if line.startswith('func Verify('))
    edit('workspace/verify.go', [(sig,sig+'\ndefer s02probe.Start("verify")()')])
(out/'overlay.json').write_text(json.dumps({'Replace':mapping}, indent=2))
