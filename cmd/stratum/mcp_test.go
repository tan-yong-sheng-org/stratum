package main

import (
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

func TestParseMCPArgs(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		dir     string
		host    string
		wantErr string
	}{
		{name: "no arguments", args: nil},
		{name: "a config dir", args: []string{"config"}, dir: "config"},
		{name: "a host flag", args: []string{"config", "--host", "box"}, dir: "config", host: "box"},
		{name: "a host flag with a value", args: []string{"--host=box", "config"}, dir: "config", host: "box"},
		{name: "the host flag without a value", args: []string{"config", "--host"}, wantErr: "--host needs a machine name"},
		{name: "the host flag with an empty value", args: []string{"config", "--host="}, wantErr: "--host needs a machine name"},
		{name: "the host flag taking the next flag", args: []string{"config", "--host", "--cwd"}, wantErr: "--host needs a machine name"},
		{name: "the host flag taking the next flag, inline", args: []string{"config", "--host=--cwd"}, wantErr: "--host needs a machine name"},
		{name: "an unknown flag", args: []string{"config", "--verbose"}, wantErr: "unexpected argument"},
		{name: "two config dirs", args: []string{"one", "two"}, wantErr: "unexpected argument"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a, err := parseMCPArgs(tc.args)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("parseMCPArgs(%q) = %+v, want an error", tc.args, a)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("parseMCPArgs(%q) error %q, want it to contain %q", tc.args, err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseMCPArgs(%q): %v", tc.args, err)
			}
			if a.Dir != tc.dir {
				t.Errorf("dir = %q, want %q", a.Dir, tc.dir)
			}
			if a.Host != tc.host {
				t.Errorf("host = %q, want %q", a.Host, tc.host)
			}
		})
	}
}

func TestCheckMCPHost(t *testing.T) {
	doc := &config.Doc{
		Dir: "config",
		Config: &config.Config{
			Machines: map[string]config.Machine{"box": {}},
		},
	}
	if err := checkMCPHost(doc, "box"); err != nil {
		t.Fatalf("checkMCPHost(box): %v", err)
	}
	if err := checkMCPHost(doc, ""); err != nil {
		t.Fatalf("checkMCPHost(no host): %v", err)
	}
	err := checkMCPHost(doc, "ghost")
	if err == nil {
		t.Fatal("checkMCPHost(ghost) = nil, want an error")
	}
	if !strings.Contains(err.Error(), "no machine named") {
		t.Fatalf("checkMCPHost(ghost) error %q, want it to name the missing machine", err)
	}
}
