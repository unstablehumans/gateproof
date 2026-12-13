package report_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/report"
)

func TestJSONRoundTrips(t *testing.T) {
	r := report.Build(testResult(), "assessment-json", time.Minute)

	data, err := json.Marshal(r)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var back report.Report
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !reflect.DeepEqual(r, back) {
		t.Errorf("round trip changed the report:\n want %+v\n got  %+v", r, back)
	}
}

func TestJSONContractValuesAreCanonical(t *testing.T) {
	result := testResult()
	failed := testResult().Scenarios[0]
	failed.Verdict = evaluator.VerdictError
	failed.GateRuns = nil
	result.Scenarios = append(result.Scenarios, failed)

	data, err := json.Marshal(report.Build(result, "id", time.Second))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, fragment := range []string{
		`"state":"COMPLETED"`,
		`"verdict":"BLOCKED"`,
		`"verdict":"ERROR"`,
		`"category":"CRYPTO"`,
		`"severity":"high"`,
	} {
		if !strings.Contains(string(data), fragment) {
			t.Errorf("JSON does not contain %s:\n%s", fragment, data)
		}
	}
}

func TestJSONExcludesGateArguments(t *testing.T) {
	data, err := json.Marshal(report.Build(testResult(), "id", time.Second))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(data), "gp-synthetic-secret-value") {
		t.Fatal("report JSON contains a gate argument value")
	}
}
