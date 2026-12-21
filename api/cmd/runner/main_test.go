package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSocket(t *testing.T) {
	if _, err := listen("relative"); err == nil {
		t.Fatal("relative socket accepted")
	}
	dir, err := os.MkdirTemp("/tmp", "study-socket-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	existing := filepath.Join(dir, "file")
	if err := os.WriteFile(existing, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := listen(existing); err == nil {
		t.Fatal("existing file replaced")
	}
	if data, err := os.ReadFile(existing); err != nil || string(data) != "keep" {
		t.Fatal("file changed")
	}
	path := filepath.Join(dir, "socket")
	ln, err := listen(path)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	info, err := os.Lstat(path)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("socket permissions: %v %v", info, err)
	}
	if _, err := listen(path); err == nil {
		t.Fatal("active socket replaced")
	}
}
