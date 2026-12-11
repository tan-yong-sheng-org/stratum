package apply

// What the link hash is made of.
//
// The hash compares the merged client config, the public URL the origin
// hands out, the SSH config and the client's own scripts. A rotated URL
// or an edited script leaves the config hash unchanged, so those have to
// be folded in separately or a changed pairing would keep the old one.

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// clientScriptHash digests the client's link-side scripts. The link
// behaviour is in these files, so a plugin that ships a changed script
// has a different link even when its TOML config is unchanged.
//
// A script that cannot be read hashes as a fixed marker rather than
// as "nothing": the skip must not treat an unreadable script as a
// known state.
func clientScriptHash(dir string, c *config.ClientPlugin) string {
	// The same defaults applyClient falls back to: a client that omits
	// [scripts] still runs link.sh and remote-link.sh, so an edit to
	// either must change the hash. Hashing only declared names made an
	// edited default script invisible and apply skipped the re-link.
	link := c.Scripts.Link
	if link == "" {
		link = "link.sh"
	}
	remote := c.Scripts.RemoteLink
	if remote == "" {
		remote = "remote-link.sh"
	}
	names := []string{link, remote}
	// The helper files a control-plane script sources or calls. An edit
	// to one of them changes what the link does, so it has to change the
	// hash too - otherwise a changed helper is applied only on --force.
	names = append(names, c.Scripts.Aux...)
	// A client that batches its links has a second control-plane script:
	// a change to it changes what the link does just as link.sh does.
	if c.Scripts.LinkBatch != "" {
		names = append(names, c.Scripts.LinkBatch)
	}
	h := sha256.New()
	for _, rel := range names {
		data, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			h.Write([]byte(rel + "\x00unreadable\x00"))
			continue
		}
		h.Write([]byte(rel + "\x00"))
		h.Write(data)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// clientSSHConfig asks the origin for an SSH config Host block for this
// machine. It returns the block text (HostName, User, Port, IdentityFile,
// CertificateFile, ...) or "" when the origin cannot provide one.
//
// The output is filtered to the SSH config itself. An origin wraps a
// vendor CLI, and that CLI may print notices of its own - an upgrade
// reminder, for example - on stdout. Those lines are not ssh_config
// directives, and ssh refuses a file that contains them ("bad
// configuration options"), so they are dropped here rather than at every
// consumer.
//
// The client script writes the block to a file under the fleet's state
// directory and points its CLI at it with `ssh -F`, so the key material
// never touches the user's ~/.ssh/config.
// originHasVerb reports whether the origin plugin declares verb. The
// kit refuses a verb that is absent rather than calling a script that
// will fail, and the client link path must honour the same contract:
// an origin without ssh-config has no SSH endpoint to hand out, so the
// link proceeds without one instead of aborting the apply.

func clientSSHConfig(mc *ctx) (string, error) {
	if !mc.originHasVerb("ssh-config") {
		return "", nil
	}
	out, code, err := runCapture(mc.script, []string{"ssh-config", mc.name}, mc.env)
	if err != nil {
		return "", fmt.Errorf("resolve ssh config for %s: %w", mc.name, err)
	}
	if code != 0 {
		return "", fmt.Errorf("origin ssh-config for %s exited %d", mc.name, code)
	}
	block := sshConfigBlock(out)
	// The block must name a Host and a HostName to be usable.
	if !strings.Contains(block, "HostName") {
		return "", nil
	}
	return block, nil
}

// clientLinkHash folds the values a link depends on into the string the
// hash sidecar stores. The sidecar is a world-readable file next to the
// record, and the SSH config it would otherwise carry verbatim can
// contain key paths and user names, so only a digest is persisted.

// clientLinkHash folds the values a link depends on into the string the
// hash sidecar stores. The sidecar is a world-readable file next to the
// record, and the SSH config it would otherwise carry verbatim can
// contain key paths and user names, so only a digest is persisted.
func clientLinkHash(configHash, publicURL, sshConfig, scriptHash string) string {
	sum := sha256.Sum256([]byte(configHash + "\npublic_url=" + publicURL +
		"\nssh_config=" + sshConfig + "\nscripts=" + scriptHash))
	return hex.EncodeToString(sum[:])
}

// sshConfigBlock extracts the ssh_config directives from a blob of output.
//
// An ssh_config file is a sequence of directives and comments. A line that
// is neither a known directive nor a comment is not part of the config, so
// it is dropped. The Host line starts the block; everything after it that
// parses as a directive belongs to it.

// sshConfigBlock extracts the ssh_config directives from a blob of output.
//
// An ssh_config file is a sequence of directives and comments. A line that
// is neither a known directive nor a comment is not part of the config, so
// it is dropped. The Host line starts the block; everything after it that
// parses as a directive belongs to it.
func sshConfigBlock(out string) string {
	var kept []string
	inHost := false
	for _, line := range strings.Split(out, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			// A comment is legal in ssh_config; keep it only inside the
			// block, so a banner from the CLI does not ride along.
			if inHost {
				kept = append(kept, trimmed)
			}
			continue
		}
		// The key is the first whitespace-separated word. ssh_config
		// allows tabs and runs of spaces between a keyword and its
		// value, so cutting on a single space dropped valid
		// tab-separated directives.
		fields := strings.Fields(trimmed)
		if len(fields) == 0 {
			continue
		}
		key := fields[0]
		if !sshConfigDirectives[strings.ToLower(key)] {
			continue
		}
		if strings.EqualFold(key, "host") {
			// A second Host starts a new block; the kit only needs the
			// first one, so anything after it is dropped.
			if inHost {
				break
			}
			inHost = true
		}
		kept = append(kept, trimmed)
	}
	return strings.Join(kept, "\n")
}

// sshConfigDirectives are the ssh_config keywords the kit understands.
// A line whose first word is not one of these is not an ssh_config
// directive, whatever else it may be.

// sshConfigDirectives are the ssh_config keywords the kit understands.
// A line whose first word is not one of these is not an ssh_config
// directive, whatever else it may be.
var sshConfigDirectives = map[string]bool{
	"host": true, "hostname": true, "user": true, "port": true,
	"identityfile": true, "certificatefile": true, "identitiesonly": true,
	"userknownhostsfile": true, "globalknownhostsfile": true,
	"stricthostkeychecking": true, "updatehostkeys": true,
	"proxycommand": true, "proxyjump": true, "identityagent": true,
	"forwardagent": true, "controlpath": true, "controlmaster": true,
	"batchmode": true, "connecttimeout": true, "serveraliveinterval": true,
	"compression": true, "cipher": true, "preferredauthentications": true,
	"pubkeyauthentication": true, "passwordauthentication": true,
	"kbdinteractiveauthentication": true, "hostkeyalgorithms": true,
	"canonicalizehostname": true, "canonicaldomains": true,
	"sendenv": true, "setenv": true, "localforward": true, "remoteforward": true,
	"dynamicforward": true, "requesttty": true, "sessiontype": true,
	"remotecommand": true, "loglevel": true, "logfacility": true,
	"hostbasedauthentication": true, "gssapiauthentication": true,
	"gssapikeyexchange": true, "gssapitrustdns": true, "gssapiclientidentity": true,
	"addkeystoagent": true, "ignoreunknown": true,
}

// clientPortURL asks the origin for the public URL of one published port
// (origins that implement the `url` verb, e.g. instabox). It returns ""
// when no port is configured or the origin cannot answer, leaving the
// remote script to fall back to its own discovery (tailscale).

// clientPortURL asks the origin for the public URL of one published port
// (origins that implement the `url` verb, e.g. instabox). It returns ""
// when no port is configured or the origin cannot answer, leaving the
// remote script to fall back to its own discovery (tailscale).
func clientPortURL(mc *ctx, port string) string {
	if port == "" {
		return ""
	}
	out, code, err := runCapture(mc.script, []string{"url", mc.name, port}, mc.env)
	if err != nil || code != 0 {
		return ""
	}
	return strings.TrimSpace(strings.SplitN(out, "\n", 2)[0])
}

// captureOutput runs a remote command and returns stdout/stderr combined,
// the exit code, and any transport error.

// clientSSHConfig asks the origin for an SSH config Host block for this
// machine. It returns the block text (HostName, User, Port, IdentityFile,
// CertificateFile, ...) or "" when the origin cannot provide one.
//
// The output is filtered to the SSH config itself. An origin wraps a
// vendor CLI, and that CLI may print notices of its own - an upgrade
// reminder, for example - on stdout. Those lines are not ssh_config
// directives, and ssh refuses a file that contains them ("bad
// configuration options"), so they are dropped here rather than at every
// consumer.
//
// The client script writes the block to a file under the fleet's state
// directory and points its CLI at it with `ssh -F`, so the key material
// never touches the user's ~/.ssh/config.
// originHasVerb reports whether the origin plugin declares verb. The
// kit refuses a verb that is absent rather than calling a script that
// will fail, and the client link path must honour the same contract:
// an origin without ssh-config has no SSH endpoint to hand out, so the
// link proceeds without one instead of aborting the apply.
func (mc *ctx) originHasVerb(verb string) bool {
	if mc.m.Origin == nil {
		return false
	}
	inst, ok := mc.d.Config.Origins[*mc.m.Origin]
	if !ok {
		return false
	}
	plugin := mc.d.Origins[inst.Type]
	if plugin == nil {
		return false
	}
	return hasVerb(plugin.Verbs, verb)
}
