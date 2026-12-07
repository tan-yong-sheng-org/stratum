// Secrets: staging a secret value as a file on the target, and turning
// the secret_env map into machine environment.
//
// A secret value is never passed as an argument: an argument is visible in
// the machine's process table. It is written to a file with mode 0600 and
// the path is passed instead.

package apply

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

func stageSecrets(mc *ctx, comps []*config.Component, secretsDir, runDir string) error {
	seenFiles := map[string]bool{}
	var pushes [][2]string // remote, content
	var dirs []string
	envLines := map[string]string{}

	for _, c := range comps {
		for name, b := range c.SecretBindings {
			value, err := resolveSecret(mc.d, name)
			if err != nil {
				return fmt.Errorf("component %s secret %s: %w", c.Name, name, err)
			}
			if b.File != "" && !seenFiles[b.File] {
				seenFiles[b.File] = true
				pushes = append(pushes, [2]string{secretsDir + "/" + b.File, value})
				dirs = append(dirs, filepath.Dir(secretsDir+"/"+b.File))
			}
			if b.Env != "" {
				envLines[b.Env] = value
			}
		}
	}

	allDirs := append([]string{secretsDir, runDir + "/components"}, dirs...)
	if err := mc.mkdir(allDirs); err != nil {
		return fmt.Errorf("mkdir secrets: %w", err)
	}
	// The secrets dir holds raw values: owner-only traversal. Nested dirs
	// stay protected through this parent.
	if err := mc.exec("chmod 700 '"+secretsDir+"'", nil); err != nil {
		return fmt.Errorf("chmod secrets dir: %w", err)
	}

	for _, p := range pushes {
		tmp, err := writeTemp(p[1])
		if err != nil {
			return err
		}
		err = mc.push(tmp, p[0])
		os.Remove(tmp)
		if err != nil {
			return fmt.Errorf("push secret %s: %w", p[0], err)
		}
	}
	if len(pushes) > 0 {
		var chmods []string
		for _, p := range pushes {
			chmods = append(chmods, "chmod 600 '"+p[0]+"'")
		}
		if err := mc.exec(strings.Join(chmods, " && "), nil); err != nil {
			return fmt.Errorf("chmod secrets: %w", err)
		}
	}

	if len(envLines) > 0 {
		var sb strings.Builder
		for _, k := range sortedKeys(envLines) {
			sb.WriteString("export " + k + "=" + shellQuote(envLines[k]) + "\n")
		}
		tmp, err := writeTemp(sb.String())
		if err != nil {
			return err
		}
		defer os.Remove(tmp)
		if err := mc.push(tmp, secretsDir+"/exec.env"); err != nil {
			return fmt.Errorf("push exec.env: %w", err)
		}
		if err := mc.exec("chmod 600 '"+secretsDir+"/exec.env'", nil); err != nil {
			return err
		}
	}
	return nil
}

// kitLandingDir is where the kit keeps its own files on a machine, relative
// to $HOME. machine.env and the kit receipt live there.
