package backend

import (
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/language"
)

func TestPrivateReviewBinding(t *testing.T) {
	j := Job{TargetPath: "api", Commands: []Command{{Program: "go", Path: "/trusted/go"}}}
	cfg := &config.Config{}
	r := engine.Resolution{Target: language.Target{ID: "api", Path: "api", Language: "go"}, Manifest: "go.mod", Declared: true}
	g := []gates.Gate{{Name: "tests", Executable: "go", Scope: "api"}}
	ids := []string{"CRYPTO-001"}
	bind := func() [32]byte {
		v, err := j.ExecutionDigest(r, g, cfg, ids, "v1")
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	original := bind()
	for _, mutate := range []func(){
		func() { g[0].Scope = "." },
		func() { g[0].Timeout = time.Minute },
		func() { g[0].Arguments = []string{"test"}; j.Commands[0].Arguments = []string{"test"} },
		func() { j.Commands[0].Path = "/other/go" },
		func() { r.Manifest = "api/go.mod" },
		func() { r.Target.Metadata = map[string]string{"module": "changed"} },
		func() { cfg.Limits.OutputBytes = 123 },
		func() { ids[0] = "CRYPTO-002" },
		func() { j.TargetPath = ""; j.Target = "api" },
	} {
		before := bind()
		mutate()
		if before == bind() {
			t.Fatal("execution change lost")
		}
	}
	s := New(Options{})
	defer s.Close()
	in := launch{ID: "run", Catalog: "v1"}
	rev := object{"catalog_version": "v1"}
	until := time.Now().Add(time.Minute)
	v := &session{ctx: t.Context(), expires: until, reviews: map[string]binding{"run": {input: digest(in.Setup), effective: digest(rev), operation: original, until: until}}}
	j.Operation = bind()
	if _, _, f := s.admit(v, in, &j, rev); f != stale {
		t.Fatal("private change did not invalidate admission")
	}
}
