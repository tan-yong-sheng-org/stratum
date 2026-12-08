package config

// Where a client's per-machine link records live.
//
// The record is written by the client's own link script and read back by
// stratum, so both sides have to agree on one directory. The directory
// used to be named after the plugin's own directory, which meant two
// clients with the same plugin name from different sources shared one
// directory and one link overwrote the other's record. The directory now
// follows the client key, and the scripts learn it from an environment
// variable.

import (
	"os"
	"path/filepath"
	"strings"
)

// ClientRecordSegment is the directory name a client's per-machine link
// records live under, under <state>/client-links/.
//
// It is named after the plugin directory, because the client's own scripts
// write there: a segment no script ever creates would never be found, so
// the link would be repeated forever. A qualified key ("user/t3",
// "fleet/t3") gets a qualified segment, because its plugin directory has
// the same basename as another client's and the two would otherwise share
// one directory - one link would overwrite the other's record. An
// unqualified key keeps the bare name, so an installed fleet keeps its
// records where they already are.
//
// The client scripts learn a qualified segment from
// STRATUM_CLIENT_RECORD_DIR, which apply and delete set to the directory
// this function names.
func (d *Doc) ClientRecordSegment(client string) string {
	segment := filepath.Base(d.PluginDir("clients", client))
	if segment == "." || segment == string(filepath.Separator) || segment == "" {
		segment = client
	}
	namespace := ""
	if i := strings.LastIndex(client, "/"); i > 0 {
		namespace = client[:i]
	}
	if namespace == "" {
		return segment
	}
	// A bundle that predates per-client record directories hardcodes
	// the bare directory, so the record would be written there and
	// looked for here, and the link would be repeated on every apply.
	// Such a client keeps the bare directory, exactly as before: the
	// record stays findable, and the config check reports the
	// collision instead of hiding it.
	if !d.clientScriptsUseRecordDir(client) {
		return segment
	}
	return qualifiedSegment(namespace) + "-" + segment
}

// qualifiedSegment turns a key namespace into a plain directory name.
// The namespace comes from the config (a source name), so it may hold
// anything; a directory name may not.
func qualifiedSegment(namespace string) string {
	var b strings.Builder
	for _, r := range namespace {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-', r == '.':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	out := b.String()
	if !plainKeyName(out) {
		return "ns"
	}
	return out
}

// ClientRecordDir is the directory a client plugin keeps its per-machine
// link records in: <state>/client-links/<segment>.
func (d *Doc) ClientRecordDir(client string) string {
	return filepath.Join(d.Dir, "client-links", d.ClientRecordSegment(client))
}

// clientScriptsUseRecordDir reports whether the client's own scripts
// write their link records where stratum tells them to.
//
// The record is written by the client's link script; stratum only reads
// it back. A script that predates STRATUM_CLIENT_RECORD_DIR hardcodes
// the bare directory, so a qualified client would have its record
// written in one place and looked for in another. That client keeps the
// bare directory until its bundle is re-ejected.
func (d *Doc) clientScriptsUseRecordDir(client string) bool {
	if d.recordDirCapable == nil {
		d.recordDirCapable = map[string]bool{}
	}
	if capable, ok := d.recordDirCapable[client]; ok {
		return capable
	}
	capable := d.detectClientScriptsUseRecordDir(client)
	d.recordDirCapable[client] = capable
	return capable
}

// detectClientScriptsUseRecordDir reads the client's scripts to see
// whether they know the record directory variable.
func (d *Doc) detectClientScriptsUseRecordDir(client string) bool {
	c := d.Clients[client]
	if c == nil {
		return false
	}
	dir := d.PluginDir("clients", client)
	for _, rel := range []string{clientLinkScript(c), c.Scripts.Unlink} {
		if rel == "" {
			continue
		}
		path := rel
		if !filepath.IsAbs(path) {
			path = filepath.Join(dir, rel)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return false
		}
		if !strings.Contains(string(data), "STRATUM_CLIENT_RECORD_DIR") {
			return false
		}
	}
	return true
}

// clientLinkScript is the script a client links with: the one it names,
// or the kit's default.
func clientLinkScript(c *ClientPlugin) string {
	if c.Scripts.Link != "" {
		return c.Scripts.Link
	}
	return "link.sh"
}
