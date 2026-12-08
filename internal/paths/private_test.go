package paths

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Private closes notes to others and keeps a script a script: a restored backup that
// lost the bit would show it as a change in the next backup.
func TestPrivateKeepsScripts(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Private does nothing on Windows")
	}
	dir := t.TempDir()
	note, script, sub := filepath.Join(dir, "note.md"), filepath.Join(dir, "sub", "run.sh"), filepath.Join(dir, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(note, []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(script, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(script, 0o755); err != nil { // past the umask
		t.Fatal(err)
	}
	if err := Private(dir); err != nil {
		t.Fatal(err)
	}
	for p, want := range map[string]os.FileMode{note: 0o600, script: 0o700, sub: 0o700, dir: 0o700} {
		fi, err := os.Stat(p)
		if err != nil || fi.Mode().Perm() != want {
			t.Errorf("%s: %v %v, want %v", p, fi.Mode().Perm(), err, want)
		}
	}
}
