package mcp

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/apply"
)

func TestServeTrimsALongRead(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "pull"}})
	path := filepath.Join(t.TempDir(), "big.txt")
	big := strings.Repeat("a", 300*1024)
	if err := os.WriteFile(path, []byte(big), 0o600); err != nil {
		t.Fatalf("write the file: %v", err)
	}

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"read_file","arguments":{"host":"box","path":"`+path+`"}}}`)
	if isError(t, replies[0]) {
		t.Fatalf("the read failed: %s", toolText(t, replies[0]))
	}
	text := toolText(t, replies[0])
	if len(text) > maxReadFileBytes {
		t.Errorf("the answer is %d bytes, want at most %d", len(text), maxReadFileBytes)
	}
	if !strings.Contains(text, "[stratum: file truncated at 307200 bytes]") {
		t.Errorf("the answer has no truncation marker: %q", text[len(text)-80:])
	}
	sc := structured(t, replies[0])
	if sc["truncated"] != true {
		t.Errorf("truncated = %v, want true", sc["truncated"])
	}
	if sc["bytes"] != float64(300*1024) {
		t.Errorf("bytes = %v, want %d", sc["bytes"], 300*1024)
	}
}

// TestServeTrimsAReadOverThePullLimit proves a file over the pull limit
// comes back trimmed, not refused: the answer names the size of the file it
// did not bring back.
func TestServeTrimsAReadOverThePullLimit(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "pull"}})
	path := filepath.Join(t.TempDir(), "big.txt")
	size := int64(apply.MaxReadFileBytes + 4096)
	if err := os.WriteFile(path, []byte(strings.Repeat("a", int(size))), 0o600); err != nil {
		t.Fatalf("write the file: %v", err)
	}

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"read_file","arguments":{"host":"box","path":"`+path+`"}}}`)
	if isError(t, replies[0]) {
		t.Fatalf("the read failed: %s", toolText(t, replies[0]))
	}
	text := toolText(t, replies[0])
	if len(text) > maxReadFileBytes {
		t.Errorf("the answer is %d bytes, over the %d byte cap", len(text), maxReadFileBytes)
	}
	if !strings.Contains(text, fmt.Sprintf("file truncated at %d bytes", size)) {
		t.Errorf("the answer does not name the size of the file it trimmed: %q", text[len(text)-80:])
	}
	sc := structured(t, replies[0])
	if sc["bytes"] != float64(size) {
		t.Errorf("bytes = %v, want %d", sc["bytes"], size)
	}
}

// TestServeReadsATextFileThatTurnsBinaryPastTheCap proves the binary check
// runs on the answer, not on the whole file: a file that is text where the
// answer stops and binary after it is still a text file to the caller, and
// refusing it would throw away the text it did get.
func TestServeReadsATextFileThatTurnsBinaryPastTheCap(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "pull"}})
	path := filepath.Join(t.TempDir(), "mixed.bin")
	content := strings.Repeat("a", maxReadFileBytes+4096) + "\x00binary"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write the file: %v", err)
	}

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"read_file","arguments":{"host":"box","path":"`+path+`"}}}`)
	if isError(t, replies[0]) {
		t.Fatalf("the read was refused: %s", toolText(t, replies[0]))
	}
	text := toolText(t, replies[0])
	if len(text) > maxReadFileBytes {
		t.Errorf("the answer is %d bytes, over the %d byte cap", len(text), maxReadFileBytes)
	}
	if strings.Contains(text, "binary content") {
		t.Errorf("the answer says the file is binary: %q", text)
	}
}

func TestServeRefusesABinaryRead(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "pull"}})
	path := filepath.Join(t.TempDir(), "blob.bin")
	if err := os.WriteFile(path, []byte("head\x00tail"), 0o600); err != nil {
		t.Fatalf("write the file: %v", err)
	}

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"read_file","arguments":{"host":"box","path":"`+path+`"}}}`)
	if !isError(t, replies[0]) {
		t.Fatal("a binary file was read as text")
	}
	if text := toolText(t, replies[0]); !strings.Contains(text, "is binary content, not text") {
		t.Errorf("the answer does not say the file is binary: %q", text)
	}
}

func TestServeRefusesAnOversizedWriteBeforeItReachesTheOrigin(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "push"}})
	path := filepath.Join(t.TempDir(), "big.txt")

	// The scope is checked first, so a call for a machine the server does
	// not serve is refused for that reason even with a huge body.
	oversized := strings.Repeat("a", 2*1024*1024)
	replies := serve(t, doc, Options{Hosts: []string{"box"}},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"write_file","arguments":{"host":"other","path":"`+path+`","content":"`+oversized+`"}}}`)
	if !isError(t, replies[0]) {
		t.Fatal("a write to a machine outside the scope was served")
	}
	if text := toolText(t, replies[0]); !strings.Contains(text, "outside this server's scope") {
		t.Errorf("the answer is not about the scope: %q", text)
	}
	if text := toolText(t, replies[0]); strings.Contains(text, "over the") {
		t.Errorf("the answer is about the size, but the scope comes first: %q", text)
	}
}

func TestServeRefusesAnOversizedWrite(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "push"}})
	path := filepath.Join(t.TempDir(), "big.txt")

	oversized := strings.Repeat("a", 1024*1024+1)
	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"write_file","arguments":{"host":"box","path":"`+path+`","content":"`+oversized+`"}}}`)
	if !isError(t, replies[0]) {
		t.Fatal("an oversized write was served")
	}
	if text := toolText(t, replies[0]); !strings.Contains(text, "over the 1048576 byte limit") {
		t.Errorf("the answer does not name the limit: %q", text)
	}
}

func TestServeSaysTheWrittenFileIsNotExecutable(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "push"}})
	path := filepath.Join(t.TempDir(), "note.txt")

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"write_file","arguments":{"host":"box","path":"`+path+`","content":"a line"}}}`)
	if isError(t, replies[0]) {
		t.Fatalf("the write failed: %s", toolText(t, replies[0]))
	}
	if text := toolText(t, replies[0]); !strings.Contains(text, "wrote 6 bytes to "+path+" on box") {
		t.Errorf("the answer does not report the write: %q", text)
	}
	if text := toolText(t, replies[0]); !strings.Contains(text, "not executable") {
		t.Errorf("the answer does not say the mode is not executable: %q", text)
	}
}
