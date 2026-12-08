package remote

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/icalvete/augmented-brain/internal/paths"
)

// Trust roots (guard.toml's trust_roots) are folders the user trusts with everything
// under them. Claude Code stops a folder's trust at the root of a git repository, so a
// repository cloned or a worktree made under a trusted folder still asks, and a
// background session cannot answer: session start then told the user to open Claude
// there once by hand (the failure of 6-dec, which also left that Claude open, shown in
// Claude Desktop as a session of its own). With a trust root, the program accepts the
// question for the user, as Claude's own message offers: it sets
// projects[<folder>].hasTrustDialogAccepted in ~/.claude.json. Only the program does,
// for a folder under a root the user set and saw (the guard's seal), never the
// assistant: the guard protects both files.

// ErrNotUnderRoot: the folder that would be trusted is not under any trust root.
var ErrNotUnderRoot = errors.New("the folder is not under a trust root")

// TrustTarget is the folder whose trust answer Claude reads for folder: the root of
// the git repository it lies in, the main repository for a git worktree, or the folder
// itself outside a repository. Symbolic links resolved, as Claude sees its folder.
func TrustTarget(folder string) string {
	start := filepath.Clean(folder)
	if real, err := paths.Resolve(folder); err == nil {
		start = real
	}
	if real, err := filepath.EvalSymlinks(start); err == nil {
		start = real
	}
	top := repoTop(start)
	if top == "" {
		return start
	}
	if root := WorktreeRoot(top); root != "" {
		return root
	}
	return top
}

// UnderRoot returns the trust root folder lies in (the root itself counts), or "".
// Roots and folder are compared as given and with their links resolved.
func UnderRoot(folder string, roots []string) string {
	forms := func(p string) []string {
		out := []string{filepath.Clean(p)}
		if real, err := filepath.EvalSymlinks(p); err == nil && real != out[0] {
			out = append(out, real)
		}
		return out
	}
	for _, root := range roots {
		if root == "" {
			continue
		}
		for _, r := range forms(root) {
			for _, f := range forms(folder) {
				if f == r || strings.HasPrefix(f, strings.TrimSuffix(r, string(filepath.Separator))+string(filepath.Separator)) {
					return root
				}
			}
		}
	}
	return ""
}

// TrustUnder accepts Claude's trust question for folder when the folder Claude reads
// it from (TrustTarget) is under one of roots. It returns that folder. The rest of
// ~/.claude.json stays as it was: its keys in their order and its values byte for
// byte, only re-indented as Claude writes it. Claude rewrites the file whole at times,
// with no lock, so the change is read back and written once more if a write of
// Claude's took it away.
func (s System) TrustUnder(folder string, roots []string) (string, error) {
	target := TrustTarget(folder)
	if UnderRoot(target, roots) == "" {
		return target, ErrNotUnderRoot
	}
	for try := 0; try < 2; try++ {
		if err := setTrusted(s.ClaudeJSON, target); err != nil {
			return target, err
		}
		if s.FolderTrusted(folder) {
			return target, nil
		}
	}
	return target, fmt.Errorf("%s: the trust of %s did not stay", s.ClaudeJSON, target)
}

// setTrusted sets projects[folder].hasTrustDialogAccepted to true in Claude's file.
// A missing file is an error: Claude makes it on its first start, and a file made here
// would lack everything else it keeps.
func setTrusted(file, folder string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	top, err := readObject(data)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	projects, err := readObject(top.get("projects"))
	if err != nil {
		return fmt.Errorf("%s: projects: %w", file, err)
	}
	project, err := readObject(projects.get(folder))
	if err != nil {
		return fmt.Errorf("%s: projects[%s]: %w", file, folder, err)
	}
	project.set("hasTrustDialogAccepted", json.RawMessage("true"))
	projects.set(folder, project.encode())
	top.set("projects", projects.encode())
	var out bytes.Buffer
	if err := json.Indent(&out, top.encode(), "", "  "); err != nil {
		return err
	}
	perm := os.FileMode(0o600)
	if fi, err := os.Stat(file); err == nil {
		perm = fi.Mode().Perm()
	}
	return paths.WriteAtomic(file, out.Bytes(), perm)
}

// object is a JSON object that keeps its keys in order and its values as they were.
type object struct {
	keys []string
	vals map[string]json.RawMessage
}

// readObject reads a JSON object; nil or empty data is an empty one.
func readObject(data []byte) (*object, error) {
	o := &object{vals: map[string]json.RawMessage{}}
	if len(bytes.TrimSpace(data)) == 0 {
		return o, nil
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil, errors.New("not a JSON object")
	}
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key, ok := t.(string)
		if !ok {
			return nil, errors.New("not a JSON object")
		}
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			return nil, err
		}
		o.set(key, v)
	}
	if t, err := dec.Token(); err != nil || t != json.Delim('}') {
		return nil, errors.New("not a JSON object")
	}
	if _, err := dec.Token(); err == nil {
		return nil, errors.New("more than one JSON value")
	}
	return o, nil
}

func (o *object) get(key string) json.RawMessage { return o.vals[key] }

func (o *object) set(key string, v json.RawMessage) {
	if _, ok := o.vals[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.vals[key] = v
}

// encode writes the object compact; json.Indent lays it out afterwards. Values are
// compacted, never re-encoded, so no character is escaped that was not before.
func (o *object) encode() json.RawMessage {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, k := range o.keys {
		if i > 0 {
			b.WriteByte(',')
		}
		b.Write(jsonString(k))
		b.WriteByte(':')
		if err := json.Compact(&b, o.vals[k]); err != nil {
			b.Write(o.vals[k])
		}
	}
	b.WriteByte('}')
	return b.Bytes()
}

// jsonString is s as a JSON string, with <, > and & left as they are, as Claude writes them.
func jsonString(s string) []byte {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	return bytes.TrimRight(b.Bytes(), "\n")
}
