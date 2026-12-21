package main

import (
	"strings"
	"testing"
)

// Only stop asks for confirmation. start has nothing to confirm, so it
// must not accept --yes at all: a silently ignored flag is worse than a
// rejected one, because the caller believes it did something it did not.
//
// Every case passes t.TempDir() as the positional config directory so
// the run cannot resolve the default config directory and act on real
// machines.
func TestLifecycleYesFlag(t *testing.T) {
	tests := []struct {
		name     string
		run      func([]string) error
		flag     string
		wantErr  bool
		wantText string
	}{
		{name: "start rejects --yes", run: runStart, flag: "--yes", wantErr: true, wantText: `unexpected argument "--yes"`},
		{name: "start rejects -y", run: runStart, flag: "-y", wantErr: true, wantText: `unexpected argument "-y"`},
		{name: "stop accepts --yes", run: runStop, flag: "--yes"},
		{name: "stop accepts -y", run: runStop, flag: "-y"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.run([]string{t.TempDir(), tc.flag})
			if !tc.wantErr {
				if err != nil && strings.Contains(err.Error(), "unexpected argument") {
					t.Fatalf("%s rejected %s: %v", tc.name, tc.flag, err)
				}
				return
			}
			if err == nil {
				t.Fatalf("%s accepted %s", tc.name, tc.flag)
			}
			if !strings.Contains(err.Error(), tc.wantText) {
				t.Fatalf("%s: got %v, want it to say %q", tc.name, err, tc.wantText)
			}
		})
	}
}

func TestTakeYes(t *testing.T) {
	tests := []struct {
		name    string
		in      []string
		wantYes bool
		want    []string
	}{
		{name: "no flag", in: []string{"--host", "box"}, want: []string{"--host", "box"}},
		{name: "long flag", in: []string{"--yes", "--host", "box"}, wantYes: true, want: []string{"--host", "box"}},
		{name: "short flag", in: []string{"-y", "--host", "box"}, wantYes: true, want: []string{"--host", "box"}},
		{name: "flag after other args", in: []string{"--host", "box", "--yes"}, wantYes: true, want: []string{"--host", "box"}},
		{name: "both spellings", in: []string{"--yes", "-y"}, wantYes: true, want: []string{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotYes, got := takeYes(tc.in)
			if gotYes != tc.wantYes {
				t.Errorf("takeYes(%v) yes = %v, want %v", tc.in, gotYes, tc.wantYes)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("takeYes(%v) kept %v, want %v", tc.in, got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("takeYes(%v) kept %v, want %v", tc.in, got, tc.want)
				}
			}
		})
	}
}
