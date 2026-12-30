package rules_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/thalmesh/thalmesh-messaging/go/rules"
)

func TestDerivedJobIDMatchesVectors(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "dispatch.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Rows []struct {
			Scope string `json:"scope"`
			Key   string `json:"key"`
			JobID string `json:"job_id"`
		} `json:"derived_job_id"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Rows) == 0 {
		t.Fatal("no vectors")
	}
	for _, r := range f.Rows {
		got, err := rules.DerivedJobID(r.Scope, r.Key)
		if err != nil || got != r.JobID {
			t.Errorf("DerivedJobID(%q, %q) = %q, %v, want %q", r.Scope, r.Key, got, err, r.JobID)
		}
	}
}

func TestDerivedJobIDRefusesBadInput(t *testing.T) {
	for _, c := range [][2]string{{"", "k"}, {"a\x00b", "k"}, {"private", ""}, {"private", "\xff"}} {
		if got, err := rules.DerivedJobID(c[0], c[1]); err == nil {
			t.Errorf("DerivedJobID(%q, %q) = %q, want an error", c[0], c[1], got)
		}
	}
}
