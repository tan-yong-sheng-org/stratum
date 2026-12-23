// Moving files to and from a machine: the pull and push verbs, exported.
//
// The apply package speaks to an origin in its own argv shape, so a caller
// outside it cannot move a file without learning that shape. These helpers
// are the seam: the MCP server hands over a machine name and two paths, and
// the origin's verbs do the rest.

package apply

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// MaxReadFileBytes bounds the file ReadFile will bring back.
//
// It is also the largest content write_file will send. A file past the
// limit is not refused: the read hands back the first MaxReadFileBytes
// bytes with the file's real size beside them, so the caller can trim the
// answer and say how much was left out.
const MaxReadFileBytes = 1 << 20

// TransferOptions is one file transfer.
type TransferOptions struct {
	Host   string // machine name; required
	Remote string // path on the machine; required
	Local  string // path on this computer; required
}

// Push copies a local file to a machine.
func Push(d *config.Doc, opts TransferOptions) error {
	c, err := machineCtx(d, opts.Host, "push")
	if err != nil {
		return err
	}
	return c.push(opts.Local, opts.Remote)
}

// Pull copies a file from a machine to a local path.
func Pull(d *config.Doc, opts TransferOptions) error {
	c, err := machineCtx(d, opts.Host, "pull")
	if err != nil {
		return err
	}
	return c.pull(opts.Remote, opts.Local)
}

// WriteFile writes content to a path on a machine.
//
// The origin verbs move files, not bytes, so the content goes through a
// temporary file. The temporary directory is removed either way, so a
// failed write leaves nothing behind.
func WriteFile(d *config.Doc, host, remote string, content []byte) error {
	dir, err := os.MkdirTemp("", "stratum-write-")
	if err != nil {
		return fmt.Errorf("create temporary directory: %w", err)
	}
	defer os.RemoveAll(dir)

	local := filepath.Join(dir, "payload")
	if err := os.WriteFile(local, content, 0o600); err != nil {
		return fmt.Errorf("write temporary file: %w", err)
	}
	return Push(d, TransferOptions{Host: host, Remote: remote, Local: local})
}

// ReadFile reads a file from a machine.
//
// The file lands in a temporary directory that is removed once the content
// is in hand. A file over MaxReadFileBytes comes back as its first
// MaxReadFileBytes bytes with the file's real size beside them, so a
// caller can trim the answer and say how much was left out.
func ReadFile(d *config.Doc, host, remote string) ([]byte, int64, error) {
	dir, err := os.MkdirTemp("", "stratum-read-")
	if err != nil {
		return nil, 0, fmt.Errorf("create temporary directory: %w", err)
	}
	defer os.RemoveAll(dir)

	local := filepath.Join(dir, "payload")
	if err := Pull(d, TransferOptions{Host: host, Remote: remote, Local: local}); err != nil {
		return nil, 0, err
	}
	info, err := os.Stat(local)
	if err != nil {
		return nil, 0, fmt.Errorf("read pulled file: %w", err)
	}
	content, err := readPrefix(local, info.Size(), MaxReadFileBytes)
	if err != nil {
		return nil, 0, fmt.Errorf("read pulled file: %w", err)
	}
	return content, info.Size(), nil
}

// readPrefix reads the start of a file, at most limit bytes of it.
//
// The size is the one os.Stat reported, so the buffer is the smaller of the
// file and the limit: a small file is not read into a big buffer.
func readPrefix(path string, size, limit int64) ([]byte, error) {
	if size > limit {
		size = limit
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	buf := make([]byte, size)
	n, err := io.ReadFull(f, buf)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, err
	}
	return buf[:n], nil
}

// PortURL asks the origin for the public URL of one published port.
//
// The url verb belongs to the origins that can publish a port (instabox,
// sandscale). The answer is the URL a client should reach; the origin
// publishes the port as a side effect, so asking twice is harmless.
func PortURL(d *config.Doc, host, port string) (string, error) {
	c, err := machineCtx(d, host, "url")
	if err != nil {
		return "", err
	}
	// The URL comes on stdout; a diagnostic on stderr must not be able to
	// become the URL, so the two streams are kept apart. Each one is
	// capped, the same cap Exec uses.
	var stdout, stderr cappedBuffer
	stdout.cap = execOutputCap
	stderr.cap = execOutputCap
	code, err := runCaptureSplitTo(c.script, []string{"url", c.name, port}, c.env, 0, nil, &stdout, &stderr)
	if err != nil {
		return "", err
	}
	out := stdout.text()
	if code != 0 {
		// The reason a url verb failed is what the origin said about it,
		// and it says it on stderr. Stdout is the fallback for an origin
		// that reports the failure there instead. The origin's own words
		// can carry a credential, so they are scrubbed before they reach
		// the error.
		secrets := c.secretValues()
		msg := scrubCredentials(strings.TrimSpace(stderr.text()), secrets)
		if msg == "" {
			msg = scrubCredentials(strings.TrimSpace(out), secrets)
		}
		if msg == "" {
			return "", fmt.Errorf("origin url exited %d", code)
		}
		return "", fmt.Errorf("origin url exited %d: %s", code, msg)
	}
	// The origin prints the URL on the first line; anything after it is
	// noise the caller does not need.
	url := strings.TrimSpace(strings.SplitN(out, "\n", 2)[0])
	if url == "" {
		return "", fmt.Errorf("origin %s (%s) returned no url for port %s", c.name, c.originType, port)
	}
	return url, nil
}

// machineCtx builds the remote context for a machine and checks that its
// origin carries the verb the caller needs. The checks mirror Exec: a
// machine with no origin, an origin that is not loaded, and an origin
// without the verb are each their own error, so the caller can say which.
func machineCtx(d *config.Doc, host, verb string) (*ctx, error) {
	m, ok := d.Config.Machines[host]
	if !ok {
		return nil, fmt.Errorf("no machine named %q", host)
	}
	if m.Origin == nil {
		return nil, fmt.Errorf("machine %q has no origin; stratum cannot reach it", host)
	}
	// Config validation rejects a machine whose origin is not declared, so
	// inst is always present for a validated document.
	instance := *m.Origin
	inst := d.Config.Origins[instance]
	plugin := d.Origins[inst.Type]
	if plugin == nil {
		return nil, fmt.Errorf("origin plugin %q is not loaded", inst.Type)
	}
	if !hasVerb(plugin.Verbs, verb) {
		return nil, fmt.Errorf("origin %s (%s) does not support the %q verb", instance, inst.Type, verb)
	}
	return newCtx(d, host, m)
}

// pullMessage is the error text for a failed pull. The origin's own output
// is the reason a transfer failed ("no such file", a permission error), so
// it travels with the error instead of being dropped.
func pullMessage(code int, out string) string {
	msg := strings.TrimSpace(out)
	if msg == "" {
		return fmt.Sprintf("origin pull exited %d", code)
	}
	return fmt.Sprintf("origin pull exited %d: %s", code, msg)
}
