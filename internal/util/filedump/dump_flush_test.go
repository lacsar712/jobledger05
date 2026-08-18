package filedump

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestWriteAllFlushesLargeBody guards against the original bug where WriteAll
// wrote into a bufio.Writer and returned without flushing: a body larger than
// the default 4 KiB buffer must still be fully persisted to disk.
func TestWriteAllFlushesLargeBody(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "large.txt")
	body := strings.Repeat("x", 8192) // twice the default bufio buffer size
	if err := WriteAll(path, body); err != nil {
		t.Fatalf("WriteAll: %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(body) {
		t.Fatalf("len=%d want %d (flush did not persist the full body)", len(got), len(body))
	}
	if string(got) != body {
		t.Fatal("content mismatch on large body")
	}
}

// TestWriteAllEmptyBody ensures an empty body still creates a zero-length file
// rather than leaving nothing or a stale entry behind.
func TestWriteAllEmptyBody(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.txt")
	if err := WriteAll(path, ""); err != nil {
		t.Fatalf("WriteAll: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() != 0 {
		t.Fatalf("size=%d want 0", info.Size())
	}
}

// TestWriteAllOverwritesExisting ensures a second WriteAll replaces prior
// content instead of leaving buffered/partial residue from the old file.
func TestWriteAllOverwritesExisting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "replace.txt")
	long := strings.Repeat("a", 1000)
	if err := WriteAll(path, long); err != nil {
		t.Fatal(err)
	}
	short := "b"
	if err := WriteAll(path, short); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != short {
		t.Fatalf("file=%q want %q (old content not fully replaced)", got, short)
	}
}
