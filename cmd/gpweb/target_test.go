//go:build darwin || linux

package main

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestDirectoryReview(t *testing.T) {
	b, _ := fixture(t, nil)
	b.call("POST", "session", nil, 201)
	legacy := b.call("POST", "config/validate", setup(), 200)
	if legacy["target_preview"] != nil || legacy["allow_custom_targets"] != nil {
		t.Fatal(legacy)
	}
	for _, declared := range []bool{false, true} {
		for _, setting := range []string{"", "true", "false"} {
			t.Run(fmt.Sprintf("declared=%v/permission=%s", declared, setting), func(t *testing.T) {
				b, _ := fixture(t, nil)
				b.call("POST", "session", nil, 201)
				yaml := strings.Replace(document, "gates:", "target_gates:", 1)
				if declared {
					yaml += "targets: [{id: api, language: go, path: service1}]\n"
				}
				if setting != "" {
					yaml += "allow_custom_targets: " + setting + "\n"
				}
				allow := setting == "true" || (setting == "" && !declared)
				in := setup()
				delete(in, "target_id")
				in["target_preview"] = true
				in["config"] = object{"source": "explicit", "yaml": yaml}
				discovery := b.call("POST", "config/validate", in, 200)
				if discovery["allow_custom_targets"] != allow || discovery["target_preview"] != nil || discovery["assessment_id"] != nil {
					t.Fatal(discovery)
				}
				id, path := "go:.", "."
				if declared {
					id, path = "api", "service1"
				}
				in["target_path"] = path
				review := b.call("POST", "config/validate", in, 200)
				want := object{
					"target":       object{"id": id, "path": path, "language": "go"},
					"project_root": ".", "manifest": "go.mod",
					"gates": []any{object{"name": "tests", "directory": path}},
				}
				if review["target_id"] != id || !reflect.DeepEqual(review["target_preview"], want) || review["assessment_id"] == nil {
					t.Fatal(review)
				}
				req := object{"assessment_id": review["assessment_id"], "catalog_version": review["catalog_version"], "native_acknowledged": true, "setup": in}
				delete(in, "target_path")
				in["target_id"] = id
				b.call("POST", "assessments", req, 409)
				byID := b.call("POST", "config/validate", in, 200)
				if !reflect.DeepEqual(byID["target_preview"], want) {
					t.Fatal(byID)
				}
				delete(in, "target_id")
				in["target_path"] = "service1/cmd"
				if allow {
					custom := b.call("POST", "config/validate", in, 200)
					if custom["target_id"] != "custom:go:service1/cmd" || !reflect.DeepEqual(custom["targets"], discovery["targets"]) {
						t.Fatal(custom)
					}
				} else {
					for _, r := range []object{b.call("POST", "config/validate", in, 422), b.call("POST", "assessments", req, 422)} {
						if r["code"] != "AMBIGUOUS_TARGET" || strings.Contains(fmt.Sprint(r), "service1") || !strings.Contains(fmt.Sprint(r), "FORBIDDEN") {
							t.Fatal(r)
						}
					}
				}
				b.storageCount(0)
			})
		}
	}
	b.storageCount(0)
}

func TestDirectoryPolicyAndMalformedSelectors(t *testing.T) {
	b, _ := fixture(t, nil)
	b.call("POST", "session", nil, 201)
	req := b.launchInput()
	for _, bad := range []object{
		{"target_id": ""},
		{"target_preview": false},
		{"target_preview": true, "target_path": ""},
		{"target_path": "."},
		{"target_preview": true, "target_path": ".", "target_id": "go:."},
		{"target_preview": true, "target_path": nil},
		{"allow_custom_targets": true},
		{"target_preview": object{"manifest": "go.mod"}},
	} {
		in := setup()
		delete(in, "target_id")
		for k, v := range bad {
			in[k] = v
		}
		req["setup"] = in
		b.call("POST", "config/validate", in, 400)
		b.call("POST", "assessments", req, 400)
	}
	in := setup()
	delete(in, "target_id")
	in["target_preview"] = true
	for path, reason := range map[string]string{"../synthetic-private": "INVALID", "service1/absent": "UNKNOWN"} {
		in["target_path"] = path
		failure := b.call("POST", "config/validate", in, 422)
		if !strings.Contains(fmt.Sprint(failure), reason) || !strings.Contains(fmt.Sprint(failure), "target_path") {
			t.Fatal(failure)
		}
	}
	in["target_path"] = "service1"
	r := b.call("POST", "config/validate", in, 200)
	if r["allow_custom_targets"] != true || r["target_id"] != "custom:go:service1" {
		t.Fatal(r)
	}
	req["setup"] = in
	in["config"] = object{"source": "explicit", "yaml": strings.ReplaceAll(strings.Replace(document, "gates:", "target_gates:", 1), "-json", "synthetic-private")}
	b.call("POST", "config/validate", in, 403)
	b.call("POST", "assessments", req, 403)
}
