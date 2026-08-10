package gen

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteFileWithPolicy(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.txt")

	out, err := WriteFileWithPolicy(path, []byte("1"), ConflictOverwrite)
	if err != nil || out != WriteOutcomeWritten {
		t.Fatalf("first write: outcome=%v err=%v", out, err)
	}

	out, err = WriteFileWithPolicy(path, []byte("2"), ConflictKeep)
	if err != nil || out != WriteOutcomeSkipped {
		t.Fatalf("keep: outcome=%v err=%v", out, err)
	}
	if b, _ := os.ReadFile(path); string(b) != "1" {
		t.Fatalf("keep should preserve content")
	}

	out, err = WriteFileWithPolicy(path, []byte("3"), ConflictOverwrite)
	if err != nil || out != WriteOutcomeWritten {
		t.Fatalf("overwrite: outcome=%v err=%v", out, err)
	}
	if b, _ := os.ReadFile(path); string(b) != "3" {
		t.Fatalf("overwrite content")
	}
}

func TestZipMergePolicy(t *testing.T) {
	m := map[string][]byte{}
	ZipMergePolicy(ConflictOverwrite, m, "a/b", []byte("1"))
	ZipMergePolicy(ConflictOverwrite, m, "a/b", []byte("2"))
	if string(m["a/b"]) != "2" {
		t.Fatal("overwrite last")
	}
	m2 := map[string][]byte{}
	ZipMergePolicy(ConflictKeep, m2, "a/b", []byte("1"))
	ZipMergePolicy(ConflictKeep, m2, "a/b", []byte("2"))
	if string(m2["a/b"]) != "1" {
		t.Fatal("keep first")
	}
}
