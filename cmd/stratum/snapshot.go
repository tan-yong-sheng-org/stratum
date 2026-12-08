package main

import (
	"fmt"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/apply"
)

func runSnapshot(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: stratum snapshot save|list [dir] --host NAME [snapshot-name]")
	}
	sub := args[0]
	switch sub {
	case "save", "list":
	default:
		return fmt.Errorf("unknown snapshot verb %q; want save or list", sub)
	}

	dirArg, rest := splitDir(args[1:])
	opts := apply.SnapshotOptions{}
	var extra []string
	for i := 0; i < len(rest); i++ {
		switch {
		case rest[i] == "--host" && i+1 < len(rest):
			opts.Host = rest[i+1]
			i++
		case strings.HasPrefix(rest[i], "--host="):
			opts.Host = strings.TrimPrefix(rest[i], "--host=")
		default:
			extra = append(extra, rest[i])
		}
	}
	switch sub {
	case "save":
		if len(extra) > 1 {
			return fmt.Errorf("snapshot save takes at most one snapshot name")
		}
		if len(extra) == 1 {
			opts.Name = extra[0]
		}
	case "list":
		if len(extra) > 0 {
			return fmt.Errorf("snapshot list takes no arguments")
		}
	}

	doc, err := loadValidatedDoc(dirArg)
	if err != nil {
		return err
	}
	if sub == "save" {
		return apply.SnapshotSave(doc, opts)
	}
	return apply.SnapshotList(doc, opts)
}
