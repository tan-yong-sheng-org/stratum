package apply

// Linking a machine into a local app.
//
// applyClient runs the client's remote link script on the target through the
// origin, then pipes the pairing line into the local link.sh on the control
// plane. clientConfig merges the client plugin's settings with the machine's
// overrides, and configString reads a value out of that merged map.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/lockfile"
)

// applyClient links one machine into a local app: it runs the client's
// remote_link script on the target through the origin, then pipes the
// pairing line into the local link.sh on the control plane.
//
// A client that recorded a successful link for this machine is skipped,
// the same way an unchanged component is: linking is idempotent in
// intent, and re-linking mints a fresh pairing token and drives the
// local CLI for nothing. The record lives at
// client-links/<client>/<machine>.json in the state dir; the client's
// link script writes it only after the link is confirmed registered,
// and its unlink script removes it. --force re-links regardless. A link
// made or removed outside stratum is the documented blind spot.
func applyClient(mc *ctx, name string, runDir string, force bool) error {
	c := mc.d.Clients[name]
	if c == nil {
		return fmt.Errorf("client %q is not loaded", name)
	}
	merged, err := clientConfig(mc.d, mc.m, c)
	if err != nil {
		return err
	}

	localDir := mc.d.PluginDir("clients", name)

	// The link depends on values resolved from the origin, not only on
	// the client config: the public URL (explicit or derived from the
	// origin's url verb) and the SSH config the origin hands out. A
	// rotated URL or key leaves the config hash unchanged, so they are
	// resolved here and folded into the compared hash. Otherwise a
	// changed origin URL would keep the old pairing.
	publicURL := configString(merged, "public_url", "")
	if publicURL == "" {
		publicURL = clientPortURL(mc, configString(merged, "port", ""))
	}
	sshConfig, err := clientSSHConfig(mc)
	if err != nil {
		return err
	}
	// The link also depends on the client's own scripts: a plugin that
	// ships a new link.sh changes what the link does without changing
	// its TOML config. Without the scripts in the key, the changed
	// behaviour would not be applied until --force.
	scriptHash := clientScriptHash(localDir, c)
	linkHash := clientLinkHash(lockfile.ConfigHash(merged), publicURL, sshConfig, scriptHash)

	if !force && clientLinkCurrent(mc.d, name, mc.name, linkHash) {
		fmt.Printf("[skip] client %s already linked\n", name)
		return nil
	}

	// The client's declared checks run before anything is pushed or
	// minted: a missing or too-old binary is found here, not inside the
	// link script after a pairing code has been spent.
	if err := checkClientPreflight(c); err != nil {
		return fmt.Errorf("client %s preflight failed: %w", name, err)
	}

	// The remote checks run on the target, still before anything is
	// pushed there: a host without the runtime the link script needs
	// is refused before a pairing token is minted.
	if err := checkClientRemotePreflight(mc, c); err != nil {
		return fmt.Errorf("client %s remote preflight failed: %w", name, err)
	}

	remoteDir := runDir + "/clients/" + name
	if err := pushClient(mc, localDir, remoteDir); err != nil {
		return err
	}

	remoteScript := c.Scripts.RemoteLink
	if remoteScript == "" {
		remoteScript = "remote-link.sh"
	}
	localScript := c.Scripts.Link
	if localScript == "" {
		localScript = "link.sh"
	}

	ttl := configString(merged, "ttl", "15m")
	// A client that names no label gets one per machine. The label is
	// often the name the host is known by in the client's app, and that
	// name must be unique per host: a shared label means every link
	// replaces the previous one.
	label := configString(merged, "label", mc.name)
	access := configString(merged, "access", "full-access")

	remoteOut, code, err := mc.captureOutput(fmt.Sprintf("bash %s %s %s %s",
		shellQuote(remoteDir+"/"+remoteScript), shellQuote(ttl), shellQuote(label), shellQuote(publicURL)))
	if err != nil {
		return err
	}
	if code != 0 {
		// The remote script's own output can carry a one-time pairing
		// credential, so it is not repeated into the error. The exit
		// code is the contract the client script documents (3: no
		// client, 4: not ready, 5: no token).
		return fmt.Errorf("remote link exited %d; run the client's remote link script on %s for the reason", code, mc.name)
	}

	// A fresh link joins the fleet batch: the client's link_batch script
	// links every collected machine in one `environment link --from` call
	// at the end of the run. A machine that already has a record re-links
	// through link.sh, so the single path still refreshes access and
	// expiry. --force always takes the single path.
	if mc.linking != nil && !force && c.Scripts.LinkBatch != "" && !clientLinked(mc.d, name, mc.name) {
		return mc.linking.add(name, mc.name, access, label, linkHash, ttl, remoteOut)
	}

	// Some clients link over SSH rather than a minted token (herdr's
	// `hc machine add`). The origin's ssh-config verb prints a Host block;
	// the client script parses the target and key material out of it. The
	// block was resolved before the skip check, so it is in the hash.
	linkPath := filepath.Join(localDir, localScript)
	// The fourth argument is the machine name. Clients that record what they
	// linked (t3's environment id, for example) key it by machine so the
	// unlink half can find it later. Clients that do not use it ignore it.
	cmd := exec.Command("bash", linkPath, access, label, sshConfig, mc.name)
	// The script needs to know where the fleet's state lives, because it
	// may write a file there that must outlive the script (hc runs the
	// --via command later, not now).
	//
	// It also needs the record directory itself: a source-qualified
	// client ("user/t3") keeps its records apart from a same-named
	// client from another source, and only stratum knows which one
	// this is. The script falls back to the unqualified directory when
	// the variable is absent, so a script run by hand still works.
	cmd.Env = append(os.Environ(),
		"STRATUM_STATE_DIR="+mc.d.Dir,
		"STRATUM_CLIENT_RECORD_DIR="+mc.d.ClientRecordDir(name),
	)
	cmd.Stdin = strings.NewReader(remoteOut)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("local link %s: %v: %s", name, err, strings.TrimSpace(string(out)))
	}
	fmt.Print(string(out))
	if !strings.HasSuffix(string(out), "\n") {
		fmt.Println()
	}
	fmt.Printf("[ok] client %s linked\n", name)
	// The hash goes down after the link succeeded: it records which client
	// config produced this link, so a later apply knows whether the
	// recorded link still matches the config. A failed hash write leaves
	// no proof of the link; the warning is printed and the next apply
	// re-links.
	_ = recordClientLink(mc.d, name, mc.name, linkHash)
	return nil
}

// clientConfig merges the manifest [config], clients/<name>/config.toml
// [config], and the machine's overrides for this client.
func clientConfig(d *config.Doc, m config.Machine, c *config.ClientPlugin) (map[string]any, error) {
	merged := map[string]any{}
	for k, v := range c.Config {
		merged[k] = v
	}

	path := filepath.Join(d.PluginDir("clients", c.Key()), "config.toml")
	if _, err := os.Stat(path); err == nil {
		var overlay struct {
			Config map[string]any `toml:"config"`
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		if err := toml.Unmarshal(data, &overlay); err != nil {
			return nil, fmt.Errorf("clients/%s/config.toml: %w", c.Name, err)
		}
		for k, v := range overlay.Config {
			merged[k] = v
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}

	allowed := map[string]bool{}
	for _, k := range c.PerMachine {
		allowed[k] = true
	}
	for k, v := range m.Overrides[c.Name] {
		if !allowed[k] {
			return nil, fmt.Errorf("client %s override %q is not in per_machine", c.Name, k)
		}
		merged[k] = v
	}
	// A key the client accepts but does not use must not reach the link
	// hash. The override table for a name that is both a component and
	// a client feeds both, so a component-only change - a new
	// project_path, say - would otherwise change the client's hash and
	// force the environment to pair again for a value the client never
	// reads.
	for _, k := range c.IgnoredOverrides {
		delete(merged, k)
	}
	return merged, nil
}

func configString(m map[string]any, key, fallback string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok && s != "" {
			return s
		}
		return fmt.Sprint(v)
	}
	return fallback
}
