// Calling an origin plugin: find its script, hand it the instance's
// credentials, and read back what it printed.

package apply

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

func resolveSecret(d *config.Doc, name string) (string, error) {
	reg, ok := d.Config.Secrets[name]
	if !ok {
		return "", fmt.Errorf("secret %q is not in the [secrets] registry", name)
	}
	src := reg.Source
	if src == "" {
		src = "auth.json://secrets." + name
	}
	switch {
	case strings.HasPrefix(src, "auth.json://"):
		rest := strings.TrimPrefix(src, "auth.json://")
		parts := strings.SplitN(rest, ".", 2)
		if len(parts) != 2 || parts[0] != "secrets" {
			return "", fmt.Errorf("unsupported auth.json source %q", src)
		}
		auth, err := loadAuth(d.Dir)
		if err != nil {
			return "", err
		}
		v, ok := auth.Secrets[parts[1]]
		if !ok || v == "" {
			return "", fmt.Errorf("auth.json secrets.%s is empty or missing", parts[1])
		}
		return v, nil
	case strings.HasPrefix(src, "env://"):
		return os.Getenv(strings.TrimPrefix(src, "env://")), nil
	case strings.HasPrefix(src, "file://"):
		b, err := os.ReadFile(strings.TrimPrefix(src, "file://"))
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(b)), nil
	default:
		return "", fmt.Errorf("secret source %q is not supported by apply", src)
	}
}

// --- remote/origin helpers ------------------------------------------------

func originScript(d *config.Doc, pluginType string) (string, error) {
	if d.Origins[pluginType] == nil {
		return "", fmt.Errorf("no origin plugin %q", pluginType)
	}
	path := filepath.Join(d.PluginDir("origins", pluginType), "origin.sh")
	if _, err := os.Stat(path); err != nil {
		return "", fmt.Errorf("origin %s adapter %s: %w", pluginType, path, err)
	}
	return path, nil
}

func originEnv(d *config.Doc, instance string, inst config.Origin, m config.Machine) (map[string]string, error) {
	env := map[string]string{}
	auth, err := loadAuth(d.Dir)
	if err != nil {
		return nil, err
	}
	if instAuth, ok := auth.Origins[instance]; ok {
		for k, v := range instAuth {
			if s, ok := v.(string); ok && s != "" {
				env[strings.ToUpper(inst.Type)+"_"+envKey(k)] = s
			}
		}
	}
	for k, v := range config.MergeOriginSettings(inst, m.OriginSettings) {
		env["STRATUM_ORIGIN_"+envKey(k)] = v
	}
	return env, nil
}

// runCapture runs an origin.sh verb with extra env, returning stdout and exit code.
func runCapture(script string, args []string, extraEnv map[string]string) (string, int, error) {
	cmd := exec.Command("bash", append([]string{script}, args...)...)
	cmd.Env = os.Environ()
	for k, v := range extraEnv {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return string(out), ee.ExitCode(), nil
		}
		return string(out), -1, err
	}
	return string(out), 0, nil
}

// --- small helpers --------------------------------------------------------
