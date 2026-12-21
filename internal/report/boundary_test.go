package report

import (
	"bytes"
	"testing"

	"github.com/unstablehumans/gateproof/internal/usage"
)

func TestResourceSizeBoundary(t *testing.T) {
	t.Parallel()
	r := Report{SchemaVersion: SchemaVersion}
	original, err := MarshalJSONDocument(r)
	if err != nil {
		t.Fatal(err)
	}
	r.ResourceUsage = &usage.Peaks{Memory: usage.Peak{Coverage: "unavailable"}, Disk: usage.Peak{Coverage: "unavailable"}}
	data, err := marshalDocument(r, len(original))
	if err != nil || !bytes.Equal(original, data) {
		t.Fatalf("expected original document: %v", err)
	}
	if _, err := marshalDocument(r, len(original)-1); err == nil {
		t.Fatal("oversized original accepted")
	}
	data, err = MarshalJSONDocument(r)
	if err != nil || !bytes.Contains(data, []byte("resource_usage")) {
		t.Fatal("missing usage on unbounded report")
	}
}
