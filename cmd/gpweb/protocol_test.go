//go:build darwin || linux

package main

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/unstablehumans/gateproof/internal/backend"
	"github.com/unstablehumans/gateproof/internal/domain"
)

func TestControlJSONOmitsSourceBodies(t *testing.T) {
	j := backend.Job{Snapshot: domain.Snapshot{Revision: revision, Files: map[string][]byte{
		"synthetic.txt": bytes.Repeat([]byte("synthetic-body"), 1<<20),
	}}}
	data, err := json.Marshal(request{Job: j})
	if err != nil {
		t.Fatal(err)
	}
	if len(data) > 1024 || bytes.Contains(data, []byte("synthetic.txt")) {
		t.Fatalf("control document contains source data (%d bytes)", len(data))
	}
}
