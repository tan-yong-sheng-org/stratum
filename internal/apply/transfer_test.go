package apply

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// transferOriginScript is the fake origin the transfer tests drive. The kit
// calls the transfer verbs as `push <machine> <local> <remote>` and
// `pull <machine> <remote> <local>`; the fixture records the argv of every
// call and moves the file the way an origin does, so a test can check both
// what the origin was asked to do and where the bytes ended up.
const transferOriginScript = `#!/usr/bin/env bash
record() {
  printf '\037' >> "$ARGV_LOG"
  for a in "$@"; do printf '%s\036' "$a" >> "$ARGV_LOG"; done
}
case "$1" in
  push)
    record "$@"
    cp "$3" "$4"
    exit $?
    ;;
  pull)
    record "$@"
    cp "$3" "$4"
    exit $?
    ;;
  url)
    record "$@"
    printf 'https://%s.test\n' "$3"
    exit 0
    ;;
esac
exit 0
`

// writeTransferOrigin installs the transfer fixture over the shared fake
// origin and returns the argv log path.
func writeTransferOrigin(t *testing.T, dir string) string {
	t.Helper()
	log := writeFakeOrigin(t, dir)
	script := filepath.Join(dir, "origins", "fake", "origin.sh")
	if err := os.WriteFile(script, []byte(transferOriginScript), 0o755); err != nil {
		t.Fatal(err)
	}
	return log
}

// transferDoc builds a config document with one machine on the fake origin
// and returns the argv log path alongside it.
func transferDoc(t *testing.T, verbs ...string) (*config.Doc, string) {
	t.Helper()
	dir := t.TempDir()
	log := writeTransferOrigin(t, dir)
	instance := "work1"
	d := &config.Doc{
		Dir: dir,
		Config: &config.Config{
			Origins:  map[string]config.Origin{instance: {Type: "fake"}},
			Machines: map[string]config.Machine{"box": {Origin: &instance}},
		},
		Origins: map[string]*config.OriginPlugin{
			"fake": {Name: "fake", Verbs: verbs},
		},
	}
	return d, log
}

// TestPushSendsTheMachineNameFirst proves the push reaches the origin in the
// documented argv shape: the machine name leads, the local path comes before
// the remote one.
func TestPushSendsTheMachineNameFirst(t *testing.T) {
	d, log := transferDoc(t, "push", "pull")
	local := filepath.Join(t.TempDir(), "payload")
	if err := os.WriteFile(local, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	remote := filepath.Join(t.TempDir(), "payload")

	if err := Push(d, TransferOptions{Host: "box", Remote: remote, Local: local}); err != nil {
		t.Fatalf("push: %v", err)
	}

	calls := readArgvLog(t, log)
	if len(calls) != 1 {
		t.Fatalf("want one origin call, got %d: %v", len(calls), calls)
	}
	want := []string{"push", "box", local, remote}
	if strings.Join(calls[0], "\x00") != strings.Join(want, "\x00") {
		t.Fatalf("origin argv: got %v, want %v", calls[0], want)
	}
	got, err := os.ReadFile(remote)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "hello" {
		t.Fatalf("remote content: got %q, want %q", got, "hello")
	}
}

// TestPullReversesThePaths proves the pull reaches the origin in the
// documented argv shape: the machine name leads, the remote path comes
// before the local one.
func TestPullReversesThePaths(t *testing.T) {
	d, log := transferDoc(t, "push", "pull")
	remote := filepath.Join(t.TempDir(), "payload")
	if err := os.WriteFile(remote, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	local := filepath.Join(t.TempDir(), "payload")

	if err := Pull(d, TransferOptions{Host: "box", Remote: remote, Local: local}); err != nil {
		t.Fatalf("pull: %v", err)
	}

	calls := readArgvLog(t, log)
	if len(calls) != 1 {
		t.Fatalf("want one origin call, got %d: %v", len(calls), calls)
	}
	want := []string{"pull", "box", remote, local}
	if strings.Join(calls[0], "\x00") != strings.Join(want, "\x00") {
		t.Fatalf("origin argv: got %v, want %v", calls[0], want)
	}
	got, err := os.ReadFile(local)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "hello" {
		t.Fatalf("local content: got %q, want %q", got, "hello")
	}
}

// TestWriteFileLeavesNoTemporaryFile proves the write lands on the machine
// and that the temporary file it travelled through is gone afterwards.
func TestWriteFileLeavesNoTemporaryFile(t *testing.T) {
	d, _ := transferDoc(t, "push", "pull")
	remoteDir := t.TempDir()
	probe := t.TempDir()
	// The temporary file lands under TMPDIR, so pointing TMPDIR at an empty
	// directory makes "nothing left behind" observable.
	t.Setenv("TMPDIR", probe)
	remote := filepath.Join(remoteDir, "payload")

	if err := WriteFile(d, "box", remote, []byte("hello")); err != nil {
		t.Fatalf("write: %v", err)
	}

	got, err := os.ReadFile(remote)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "hello" {
		t.Fatalf("remote content: got %q, want %q", got, "hello")
	}
	entries, err := os.ReadDir(probe)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("temporary directory left behind: %v", entries)
	}
}

// TestReadFileReturnsTheContent proves a read brings the file back whole.
func TestReadFileReturnsTheContent(t *testing.T) {
	d, _ := transferDoc(t, "push", "pull")
	remote := filepath.Join(t.TempDir(), "payload")
	if err := os.WriteFile(remote, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}

	content, size, err := ReadFile(d, "box", remote)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(content) != "hello" {
		t.Fatalf("content: got %q, want %q", content, "hello")
	}
	if size != 5 {
		t.Fatalf("size: got %d, want %d", size, 5)
	}
}

// TestReadFileTrimsAnOversizedFile proves a file over the read limit comes
// back as its first bytes with the file's real size beside them, rather
// than as a refusal.
func TestReadFileTrimsAnOversizedFile(t *testing.T) {
	d, _ := transferDoc(t, "push", "pull")
	remote := filepath.Join(t.TempDir(), "payload")
	big := make([]byte, MaxReadFileBytes+4096)
	if err := os.WriteFile(remote, big, 0o600); err != nil {
		t.Fatal(err)
	}

	content, size, err := ReadFile(d, "box", remote)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if int64(len(content)) != MaxReadFileBytes {
		t.Fatalf("content: got %d bytes, want %d", len(content), MaxReadFileBytes)
	}
	if size != int64(len(big)) {
		t.Fatalf("size: got %d, want %d", size, len(big))
	}
}

// TestReadPrefixReportsTheSizeOfTheFileItRead proves the size reported is
// the size of the file the bytes came from, and the bytes are that file's
// first ones. The size comes from the open descriptor, so the two cannot
// describe two different files.
func TestReadPrefixReportsTheSizeOfTheFileItRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "payload")
	content := []byte(strings.Repeat("x", 100))
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}

	got, size, err := readPrefix(path, 10)
	if err != nil {
		t.Fatalf("read prefix: %v", err)
	}
	if size != int64(len(content)) {
		t.Fatalf("size: got %d, want %d", size, len(content))
	}
	if string(got) != string(content[:10]) {
		t.Fatalf("content: got %q, want the first 10 bytes", got)
	}
}

// TestReadPrefixReadsAFileSmallerThanTheLimitWhole proves a file that fits
// inside the limit comes back whole, and an empty file is not an error.
func TestReadPrefixReadsAFileSmallerThanTheLimitWhole(t *testing.T) {
	path := filepath.Join(t.TempDir(), "payload")
	if err := os.WriteFile(path, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, size, err := readPrefix(path, 100)
	if err != nil {
		t.Fatalf("read prefix: %v", err)
	}
	if string(got) != "hello" || size != 5 {
		t.Fatalf("content %q size %d, want hello and 5", got, size)
	}

	empty := filepath.Join(t.TempDir(), "empty")
	if err := os.WriteFile(empty, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	got, size, err = readPrefix(empty, 100)
	if err != nil {
		t.Fatalf("read prefix of an empty file: %v", err)
	}
	if len(got) != 0 || size != 0 {
		t.Fatalf("content %q size %d, want empty and 0", got, size)
	}
}

// TestTransferRefusesWhatItCannotDo proves each refusal is its own error,
// so a caller can say which one happened.
func TestTransferRefusesWhatItCannotDo(t *testing.T) {
	t.Run("unknown machine", func(t *testing.T) {
		d, _ := transferDoc(t, "push", "pull")
		err := Push(d, TransferOptions{Host: "nope", Remote: "/r", Local: "/l"})
		if err == nil || !strings.Contains(err.Error(), `no machine named "nope"`) {
			t.Fatalf("error: got %v", err)
		}
	})

	t.Run("machine without an origin", func(t *testing.T) {
		d, _ := transferDoc(t, "push", "pull")
		d.Config.Machines["box"] = config.Machine{}
		err := Push(d, TransferOptions{Host: "box", Remote: "/r", Local: "/l"})
		if err == nil || !strings.Contains(err.Error(), "has no origin") {
			t.Fatalf("error: got %v", err)
		}
	})

	t.Run("origin not loaded", func(t *testing.T) {
		d, _ := transferDoc(t, "push", "pull")
		d.Origins = map[string]*config.OriginPlugin{}
		err := Push(d, TransferOptions{Host: "box", Remote: "/r", Local: "/l"})
		if err == nil || !strings.Contains(err.Error(), `origin plugin "fake" is not loaded`) {
			t.Fatalf("error: got %v", err)
		}
	})

	t.Run("origin without the verb", func(t *testing.T) {
		d, _ := transferDoc(t, "exec")
		err := Push(d, TransferOptions{Host: "box", Remote: "/r", Local: "/l"})
		if err == nil || !strings.Contains(err.Error(), `does not support the "push" verb`) {
			t.Fatalf("error: got %v", err)
		}
	})
}

// TestPortURLAsksTheOrigin proves the URL comes from the origin's url verb
// in the documented argv shape, and that the answer is the first line.
func TestPortURLAsksTheOrigin(t *testing.T) {
	d, log := transferDoc(t, "url")

	url, err := PortURL(d, "box", "8080")
	if err != nil {
		t.Fatalf("port url: %v", err)
	}
	if url != "https://8080.test" {
		t.Fatalf("url: got %q, want %q", url, "https://8080.test")
	}

	calls := readArgvLog(t, log)
	if len(calls) != 1 {
		t.Fatalf("want one origin call, got %d: %v", len(calls), calls)
	}
	want := []string{"url", "box", "8080"}
	if strings.Join(calls[0], "\x00") != strings.Join(want, "\x00") {
		t.Fatalf("origin argv: got %v, want %v", calls[0], want)
	}
}

// TestPortURLRefusesWhatItCannotDo proves each refusal is its own error,
// so a caller can say which one happened.
func TestPortURLRefusesWhatItCannotDo(t *testing.T) {
	t.Run("unknown machine", func(t *testing.T) {
		d, _ := transferDoc(t, "url")
		_, err := PortURL(d, "nope", "8080")
		if err == nil || !strings.Contains(err.Error(), `no machine named "nope"`) {
			t.Fatalf("error: got %v", err)
		}
	})

	t.Run("origin without the verb", func(t *testing.T) {
		d, _ := transferDoc(t, "exec")
		_, err := PortURL(d, "box", "8080")
		if err == nil || !strings.Contains(err.Error(), `does not support the "url" verb`) {
			t.Fatalf("error: got %v", err)
		}
	})
}

// writeTransferOriginScript replaces the fake origin's script with the given
// body, so a test can drive an origin that writes to stderr or that fails.
func writeTransferOriginScript(t *testing.T, d *config.Doc, body string) {
	t.Helper()
	script := filepath.Join(d.Dir, "origins", "fake", "origin.sh")
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}

// TestPortURLReadsTheURLFromStdout proves the URL comes from the origin's
// stdout alone: a diagnostic on stderr cannot become the URL.
func TestPortURLReadsTheURLFromStdout(t *testing.T) {
	d, _ := transferDoc(t, "url")
	writeTransferOriginScript(t, d, `#!/usr/bin/env bash
case "$1" in
  url)
    printf 'the tunnel is warming up\n' >&2
    printf 'https://8080.test\n'
    exit 0
    ;;
esac
exit 0
`)

	url, err := PortURL(d, "box", "8080")
	if err != nil {
		t.Fatalf("port url: %v", err)
	}
	if url != "https://8080.test" {
		t.Fatalf("url: got %q, want %q", url, "https://8080.test")
	}
}

// TestPortURLReportsTheOriginFailure proves a failing origin says why: the
// message on stderr reaches the caller, with the exit code beside it.
func TestPortURLReportsTheOriginFailure(t *testing.T) {
	d, _ := transferDoc(t, "url")
	writeTransferOriginScript(t, d, `#!/usr/bin/env bash
case "$1" in
  url)
    printf 'port 8080 is not published\n' >&2
    exit 3
    ;;
esac
exit 0
`)

	url, err := PortURL(d, "box", "8080")
	if err == nil {
		t.Fatalf("port url: got %q, want an error", url)
	}
	if !strings.Contains(err.Error(), "port 8080 is not published") {
		t.Fatalf("error %q, want it to carry the origin's message", err)
	}
	if !strings.Contains(err.Error(), "exited 3") {
		t.Fatalf("error %q, want it to carry the exit code", err)
	}
}

// TestPullKeepsTheOriginDiagnosticsBounded proves a chatty origin cannot
// make the failure message grow without limit. The diagnostics are kept,
// because they are how the operator learns why the transfer failed, but
// they are capped and the cut is marked.
func TestPullKeepsTheOriginDiagnosticsBounded(t *testing.T) {
	d, _ := transferDoc(t, "pull")
	writeTransferOriginScript(t, d, `#!/usr/bin/env bash
case "$1" in
  pull)
    i=0
    while [ "$i" -lt 4000 ]; do
      printf 'a diagnostic line long enough to matter %s\n' "$i" >&2
      i=$((i + 1))
    done
    exit 1
    ;;
esac
exit 0
`)

	err := Pull(d, TransferOptions{
		Host:   "box",
		Remote: "/remote/payload",
		Local:  filepath.Join(t.TempDir(), "payload"),
	})
	if err == nil {
		t.Fatal("pull: no error, want the origin failure")
	}
	msg := err.Error()
	if len(msg) > 2*execOutputCap {
		t.Fatalf("the failure message is %d bytes, want it bounded by the origin cap", len(msg))
	}
	if !strings.Contains(msg, "output truncated") {
		t.Fatalf("the failure message has no truncation marker: %q", msg[:min(200, len(msg))])
	}
}
