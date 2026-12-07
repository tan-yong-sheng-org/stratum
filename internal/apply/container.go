package apply

import (
	"fmt"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// applyContainer converges a component that runs as a container: it pulls
// the image and recreates a detached container from the [container] recipe.
func applyContainer(mc *ctx, c *config.Component, runtime string) error {
	if c.Container == nil || c.Container.Image == "" {
		return fmt.Errorf("container runtime %s needs a [container] image", runtime)
	}
	name := "stratum-" + c.Name

	header := "set -euo pipefail\n" +
		"rt=" + shellQuote(runtime) + "\n" +
		"if ! command -v \"$rt\" >/dev/null 2>&1; then echo \"[FAIL] $rt is not installed on the target\" >&2; exit 1; fi\n" +
		"name=" + shellQuote(name) + "\n" +
		"image=" + shellQuote(c.Container.Image) + "\n" +
		"\"$rt\" pull \"$image\"\n" +
		"\"$rt\" rm -f \"$name\" >/dev/null 2>&1 || true\n"

	var run strings.Builder
	run.WriteString("\"$rt\" run -d --name \"$name\" --restart unless-stopped")
	for _, v := range sortedKeys(c.Container.Environment) {
		run.WriteString(" -e " + shellQuote(v+"="+c.Container.Environment[v]))
	}
	for _, v := range c.Container.Volumes {
		run.WriteString(" -v " + volumeArg(v))
	}
	for _, p := range c.Container.Ports {
		run.WriteString(" -p " + portArg(p))
	}
	run.WriteString(" \"$image\"")
	for _, arg := range c.Container.Command {
		run.WriteString(" " + shellQuote(arg))
	}
	run.WriteString("\n")

	script := header + run.String() + "echo \"[ok] container $name running on $rt\"\n"
	if err := mc.exec(script, nil); err != nil {
		return fmt.Errorf("container run: %w", err)
	}
	fmt.Printf("[ok] component %s container %s running\n", c.Name, name)
	return nil
}

// volumeArg renders a [container].volumes entry for podman/docker. A
// relative host path is anchored at the remote $HOME.
func volumeArg(v string) string {
	if strings.HasPrefix(v, "/") {
		return shellQuote(v)
	}
	if strings.HasPrefix(v, "~/") {
		return "\"$HOME/" + doubleQuoteEscape(strings.TrimPrefix(v, "~/")) + "\""
	}
	if strings.HasPrefix(v, "./") {
		v = strings.TrimPrefix(v, "./")
	}
	return "\"$HOME/" + doubleQuoteEscape(v) + "\""
}

func portArg(p any) string {
	switch v := p.(type) {
	case string:
		return shellQuote(v)
	case int:
		return shellQuote(fmt.Sprint(v))
	case int64:
		return shellQuote(fmt.Sprint(v))
	case float64:
		return shellQuote(fmt.Sprint(int64(v)))
	default:
		return shellQuote(fmt.Sprint(v))
	}
}

func doubleQuoteEscape(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "$", `\$`, "`", "\\`")
	return r.Replace(s)
}
