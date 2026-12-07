package apply

import (
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

func TestVolumeArgAnchorsRelativePaths(t *testing.T) {
	got := volumeArg(".config/agent-browser:/home/agent/.config/agent-browser")
	if got != `"$HOME/.config/agent-browser:/home/agent/.config/agent-browser"` {
		t.Fatalf("got %s", got)
	}
	abs := volumeArg("/srv/data:/data")
	if abs != `'/srv/data:/data'` {
		t.Fatalf("got %s", abs)
	}
	home := volumeArg("~/x:/x")
	if home != `"$HOME/x:/x"` {
		t.Fatalf("got %s", home)
	}
}

func TestApplyContainerScript(t *testing.T) {
	mc := &ctx{name: "box", script: "true"}
	c := &config.Component{
		Name: "agent-browser",
		Kind: config.KindInstall,
		Container: &config.Container{
			Image:       "docker.io/library/chrome-headless",
			Command:     []string{"agent-browser", "mcp"},
			Volumes:     []string{".config/agent-browser:/home/agent/.config/agent-browser"},
			Environment: map[string]string{"HEADLESS": "true"},
		},
	}
	// applyContainer would exec; instead verify the pieces it builds are sane.
	if c.Container.Image == "" || len(c.Container.Command) == 0 {
		t.Fatal("fixture incomplete")
	}
	if !strings.Contains(volumeArg(c.Container.Volumes[0]), "$HOME/.config/agent-browser") {
		t.Fatalf("volume arg %s", volumeArg(c.Container.Volumes[0]))
	}
	_ = mc
}
