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
		hosts   []string
		wantErr string
	}{
		{name: "no arguments", args: nil},
		{name: "a config dir", args: []string{"config"}, dir: "config"},
		{name: "a host flag", args: []string{"config", "--host", "box"}, dir: "config", hosts: []string{"box"}},
		{name: "a host flag with a value", args: []string{"--host=box", "config"}, dir: "config", hosts: []string{"box"}},
		{name: "two host flags", args: []string{"config", "--host", "box", "--host", "other"}, dir: "config", hosts: []string{"box", "other"}},
		{name: "a host flag twice in one form", args: []string{"config", "--host=box", "--host=other"}, dir: "config", hosts: []string{"box", "other"}},
		{name: "the host flag without a value", args: []string{"config", "--host"}, wantErr: "--host needs a machine name"},
		{name: "the host flag with an empty value", args: []string{"config", "--host="}, wantErr: "--host needs a machine name"},
		{name: "the host flag taking the next flag", args: []string{"config", "--host", "--cwd"}, wantErr: "--host needs a machine name"},
		{name: "the host flag taking the next flag, inline", args: []string{"config", "--host=--cwd"}, wantErr: "--host needs a machine name"},
		{name: "an unknown flag", args: []string{"config", "--verbose"}, wantErr: "unexpected argument"},
		{name: "two config dirs", args: []string{"one", "two"}, wantErr: "unexpected argument"},
		{
			name:  "the host flag twice",
			args:  []string{"config", "--host", "box", "--host", "tower"},
			dir:   "config",
			hosts: []string{"box", "tower"},
		},
		{
			name:  "the same host twice",
			args:  []string{"config", "--host", "box", "--host", "box"},
			dir:   "config",
			hosts: []string{"box"},
		},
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
			if strings.Join(a.Hosts, ",") != strings.Join(tc.hosts, ",") {
				t.Errorf("hosts = %v, want %v", a.Hosts, tc.hosts)
			}
		})
	}
}

func TestCheckMCPHosts(t *testing.T) {
	doc := &config.Doc{
		Dir: "config",
		Config: &config.Config{
			Machines: map[string]config.Machine{"box": {}, "other": {}},
		},
	}
	if err := checkMCPHosts(doc, []string{"box"}); err != nil {
		t.Fatalf("checkMCPHosts(box): %v", err)
	}
	if err := checkMCPHosts(doc, []string{"box", "other"}); err != nil {
		t.Fatalf("checkMCPHosts(box, other): %v", err)
	}
	if err := checkMCPHosts(doc, nil); err != nil {
		t.Fatalf("checkMCPHosts(no host): %v", err)
	}
	err := checkMCPHosts(doc, []string{"ghost"})
	if err == nil {
		t.Fatal("checkMCPHosts(ghost) = nil, want an error")
	}
	if !strings.Contains(err.Error(), "no machine named") {
		t.Fatalf("checkMCPHosts(ghost) error %q, want it to name the missing machine", err)
	}
	err = checkMCPHosts(doc, []string{"box", "ghost"})
	if err == nil {
		t.Fatal("checkMCPHosts(box, ghost) = nil, want an error")
	}
	if !strings.Contains(err.Error(), "no machine named \"ghost\"") {
		t.Fatalf("checkMCPHosts(box, ghost) error %q, want it to name the missing machine", err)
	}
}
