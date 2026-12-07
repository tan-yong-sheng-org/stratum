package main

import (
	"strings"
	"testing"
)

// The --allow-unlisted flag asserts that one unlisted machine on one
// origin instance is disposable, so a missing or nonsensical value
// must never be accepted. The value is INSTANCE:NAME: the same machine
// name on two origins is two different machines, and a bare name would
// waive both. A value that looks like a flag would otherwise be
// swallowed: "--allow-unlisted --dry-run" would turn an intended dry
// run into a real apply.
func TestAllowUnlistedName(t *testing.T) {
	tests := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{in: "work1:build-runner", want: "work1:build-runner"},
		{in: "work2:dev-box", want: "work2:dev-box"},
		{in: "", wantErr: true},
		{in: "build-runner", wantErr: true},
		{in: ":build-runner", wantErr: true},
		{in: "work1:", wantErr: true},
		{in: "work1:build:runner", want: "work1:build:runner"},
		{in: "--dry-run", wantErr: true},
		{in: "-f", wantErr: true},
		{in: "--force", wantErr: true},
	}
	for _, tc := range tests {
		got, err := allowUnlistedName(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Errorf("allowUnlistedName(%q) = %q, want an error", tc.in, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("allowUnlistedName(%q) failed: %v", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("allowUnlistedName(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestRunApplyRejectsAFlagAsAMachineName pins the end-to-end behaviour:
// the flag must not consume the next flag.
func TestRunApplyRejectsAFlagAsAMachineName(t *testing.T) {
	err := runApply([]string{"--allow-unlisted", "--dry-run"})
	if err == nil {
		t.Fatal("runApply accepted --dry-run as a machine name")
	}
	if !strings.Contains(err.Error(), "INSTANCE:NAME") {
		t.Fatalf("the error does not say what is wrong: %v", err)
	}
}

func TestRunApplyRejectsAMissingMachineName(t *testing.T) {
	if err := runApply([]string{"--allow-unlisted"}); err == nil {
		t.Fatal("runApply accepted --allow-unlisted with no value")
	}
	if err := runApply([]string{"--allow-unlisted="}); err == nil {
		t.Fatal("runApply accepted an empty --allow-unlisted value")
	}
}
