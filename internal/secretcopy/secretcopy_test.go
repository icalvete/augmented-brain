package secretcopy

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	scryptN = 1 << 10 // the format, not the cost, is under test
	os.Exit(m.Run())
}

var t0 = time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)

// What is copied comes back with the same passphrase, byte for byte, line ends
// included; the file never holds a value in clear.
func TestUpdateAndRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), File)
	k := NewKeys([]byte("made-up phrase"))
	values := map[string][]byte{"telegram/bot": []byte("123:made-up"), "aws/key": []byte("a b\nc\n")}
	changed, err := Update(path, k, values, t0)
	if err != nil || len(changed) != 2 {
		t.Fatalf("changed %v, %v", changed, err)
	}
	data, _ := os.ReadFile(path)
	for _, v := range values {
		if bytes.Contains(data, v) {
			t.Fatalf("a value in clear: %s", data)
		}
	}
	if !strings.Contains(string(data), "v1 telegram/bot ") {
		t.Errorf("names are in clear, as in the list: %s", data)
	}
	got, closed := NewKeys([]byte("made-up phrase")).Newest(Parse(data))
	if len(closed) != 0 || len(got) != 2 {
		t.Fatalf("got %d, closed %v", len(got), closed)
	}
	for key, v := range values {
		if !bytes.Equal(got[key].Value(), v) {
			t.Errorf("%s: %q, want %q", key, got[key].Value(), v)
		}
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
		t.Errorf("mode %v", fi.Mode().Perm())
	}
}

// Another passphrase opens nothing, and its lines are never dropped when this one
// writes.
func TestWrongPassphrase(t *testing.T) {
	path := filepath.Join(t.TempDir(), File)
	if _, err := Update(path, NewKeys([]byte("one")), map[string][]byte{"a/b": []byte("x")}, t0); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	got, closed := NewKeys([]byte("two")).Newest(Parse(data))
	if len(got) != 0 || len(closed) != 1 || closed[0] != "a/b" {
		t.Fatalf("got %v, closed %v", got, closed)
	}
	if _, err := Update(path, NewKeys([]byte("two")), map[string][]byte{"c/d": []byte("y")}, t0); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(path)
	if one, _ := NewKeys([]byte("one")).Newest(Parse(data)); string(one["a/b"].Value()) != "x" {
		t.Errorf("the other passphrase's line was lost: %s", data)
	}
}

// Nothing changed, nothing written; a changed value gets a new line and only the
// newest is kept.
func TestUpdateOnlyWhatChanged(t *testing.T) {
	path := filepath.Join(t.TempDir(), File)
	k := NewKeys([]byte("p"))
	if _, err := Update(path, k, map[string][]byte{"a/b": []byte("1")}, t0); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(path)
	if changed, err := Update(path, k, map[string][]byte{"a/b": []byte("1")}, t0.Add(time.Hour)); err != nil || changed != nil {
		t.Fatalf("unchanged: %v, %v", changed, err)
	}
	if after, _ := os.ReadFile(path); !bytes.Equal(before, after) {
		t.Error("rewritten with nothing changed")
	}
	if changed, _ := Update(path, k, map[string][]byte{"a/b": []byte("2")}, t0.Add(time.Hour)); len(changed) != 1 {
		t.Fatalf("changed %v", changed)
	}
	data, _ := os.ReadFile(path)
	if n := strings.Count(string(data), "v1 a/b "); n != 1 {
		t.Errorf("%d lines for a/b", n)
	}
	if got, _ := k.Newest(Parse(data)); string(got["a/b"].Value()) != "2" {
		t.Errorf("got %q", got["a/b"].Value())
	}
}

// Two computers that changed the same secret: git's union merge keeps both lines, and
// reading keeps the newest.
func TestUnionMergeKeepsNewest(t *testing.T) {
	k := NewKeys([]byte("p"))
	old, _ := k.Seal("a/b", []byte("old"), nil, t0)
	newer, _ := k.Seal("a/b", []byte("new"), old.Salt, t0.Add(time.Minute))
	merged := append(Format([]Line{newer}), Format([]Line{old})...)
	got, _ := k.Newest(Parse(merged))
	if string(got["a/b"].Value()) != "new" {
		t.Errorf("got %q", got["a/b"].Value())
	}
}

// A line moved to another name does not open: the name is sealed with the value.
func TestLineBoundToName(t *testing.T) {
	k := NewKeys([]byte("p"))
	l, _ := k.Seal("a/b", []byte("v"), nil, t0)
	l.Key = "c/d"
	if _, err := k.Open(l); err != ErrPassphrase {
		t.Errorf("a moved line opened: %v", err)
	}
}

// Lines it cannot read are left out, and the rest still read.
func TestParseSkipsBadLines(t *testing.T) {
	k := NewKeys([]byte("p"))
	good, _ := k.Seal("a/b", []byte("v"), nil, t0)
	data := append([]byte("garbage\nv1 x/y 1 !! !!\nv2 a/b 1 AA AA\n"), Format([]Line{good})...)
	lines := Parse(data)
	if len(lines) != 1 || lines[0].Key != "a/b" {
		t.Fatalf("lines %v", lines)
	}
}
