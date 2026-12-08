package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/icalvete/augmented-brain/internal/i18n"
	"github.com/icalvete/augmented-brain/internal/paths"
)

// The functions below change config.toml one line at a time, so the user's comments and
// layout survive. They share lineEditor, and every change is loaded back before it stays.

// AddSpace appends a space to the configuration file in dir, leaving everything else
// in the file (comments included) as it is.
func AddSpace(dir string, s *Space) error {
	f, err := openLines(dir)
	if err != nil {
		return err
	}
	cp := s.forFile()
	var b strings.Builder
	enc := toml.NewEncoder(&b)
	enc.Indent = ""
	if err := enc.Encode(struct {
		Spaces map[string]*Space `toml:"spaces"`
	}{map[string]*Space{s.Name: &cp}}); err != nil {
		return err
	}
	block := strings.TrimSpace(strings.Replace(b.String(), "[spaces]\n", "", 1))
	return f.write(strings.TrimRight(f.old, "\n") + "\n\n" + block + "\n")
}

// SetSpaceKey sets one string setting of a space in the configuration file in dir,
// changing only that line (or adding it under the space's header).
func SetSpaceKey(dir, space, key, value string) error {
	return setSpaceLine(dir, space, key, fmt.Sprintf("%s = %q", key, value))
}

// SetSpaceList sets one list setting of a space (such as untouchable_hosts): it adds
// and takes out values where the list is, however many lines it takes, keeping the
// comments in it (see setList), or adds the setting under the space's header.
func SetSpaceList(dir, space, key string, values []string) error {
	return SetSpaceListWhy(dir, space, key, values, "")
}

// SetSpaceListWhy is SetSpaceList that writes why after each value it adds, with the
// day: "# 2026-11-28, why". An empty why writes nothing.
func SetSpaceListWhy(dir, space, key string, values []string, why string) error {
	f, err := openLines(dir)
	if err != nil {
		return err
	}
	start, end, ok := f.table(space)
	if !ok {
		return errors.New(i18n.T(langOf(dir), "config.nospace", f.path, space))
	}
	comment := whyComment(why)
	if i := f.find(start, end, key); i >= 0 {
		f.setList(i, key, values, comment)
	} else {
		f.insert(start, newList(key, values, comment)...)
	}
	return f.save()
}

// RemoveSpaceKey takes one setting out of a space in the configuration file in dir,
// changing nothing else. A setting that is not there is fine.
func RemoveSpaceKey(dir, space, key string) error {
	return setSpaceLine(dir, space, key, "")
}

// setSpaceLine puts line in place of the key's setting under the space's header (all
// the lines its value takes), or adds it there. An empty line removes the key.
func setSpaceLine(dir, space, key, line string) error {
	f, err := openLines(dir)
	if err != nil {
		return err
	}
	start, end, ok := f.table(space)
	if !ok {
		return errors.New(i18n.T(langOf(dir), "config.nospace", f.path, space))
	}
	if i := f.find(start, end, key); i >= 0 {
		var with []string
		if line != "" {
			with = []string{line}
		}
		f.lines = append(f.lines[:i], append(with, f.lines[valueEnd(f.lines, i):]...)...)
		return f.save()
	}
	if line == "" {
		return nil
	}
	f.insert(start, line)
	return f.save()
}

// SetTopList sets one machine-wide list setting (production_aws_profiles,
// untouchable_hosts) in the configuration file in dir: it edits the list where it is
// (see setList), or adds it before the first table, and keeps everything else,
// comments included.
func SetTopList(dir, key string, values []string) error {
	f, err := openLines(dir)
	if err != nil {
		return err
	}
	_, end, _ := f.table("")
	if i := f.find(0, end, key); i >= 0 {
		f.setList(i, key, values, "")
		return f.save()
	}
	line := listLine(key, values)
	// Keep a blank line between the top settings and the first table.
	if end > 0 && strings.TrimSpace(f.lines[end-1]) == "" {
		f.insert(end-1, line)
	} else if end < len(f.lines) {
		f.insert(end, line, "")
	} else {
		f.insert(end, line)
	}
	return f.save()
}

// RemoveTopKey takes a top-level setting out of the configuration file in dir, all the
// lines its value takes, changing nothing else. A key that is not there is no error.
func RemoveTopKey(dir, key string) error {
	f, err := openLines(dir)
	if err != nil {
		return err
	}
	_, end, _ := f.table("")
	i := f.find(0, end, key)
	if i < 0 {
		return nil
	}
	f.lines = append(f.lines[:i], f.lines[valueEnd(f.lines, i):]...)
	return f.save()
}

// SetDefaultSpace writes default_space in the configuration file in dir, right after
// the language, changing nothing else.
func SetDefaultSpace(dir, space string) error {
	f, err := openLines(dir)
	if err != nil {
		return err
	}
	line := fmt.Sprintf("default_space = %q", space)
	_, end, _ := f.table("")
	if i := f.find(0, end, "default_space"); i >= 0 {
		f.lines[i] = line
		return f.save()
	}
	f.insert(f.find(0, end, "language")+1, line) // the top of the file when no language
	return f.save()
}

// SetLanguage writes the language in the configuration file in dir, where it is or at
// the top of the file, changing nothing else.
func SetLanguage(dir, lang string) error {
	f, err := openLines(dir)
	if err != nil {
		return err
	}
	line := fmt.Sprintf("language = %q", lang)
	_, end, _ := f.table("")
	if i := f.find(0, end, "language"); i >= 0 {
		if strings.TrimSpace(f.lines[i]) == line {
			return nil
		}
		f.lines[i] = line
		return f.save()
	}
	at := 0
	if f.find(0, end, "format") == 0 {
		at = 1
	}
	f.insert(at, line)
	return f.save()
}

// SetFormat records the version of the configuration folder, as the first line of the
// file, keeping everything else as it is. Version 1 is never written: it is what a
// file that says none means, and releases before versions were written refuse a
// setting they do not know.
func SetFormat(dir string, v int) error {
	if v <= 1 {
		return nil
	}
	f, err := openLines(dir)
	if err != nil {
		return err
	}
	line := fmt.Sprintf("format = %d", v)
	_, end, _ := f.table("")
	if i := f.find(0, end, "format"); i >= 0 {
		if strings.TrimSpace(f.lines[i]) == line {
			return nil
		}
		f.lines[i] = line
		return f.save()
	}
	f.insert(0, line)
	return f.save()
}

// listLine writes a list setting the way TOML reads it back: key = ["a", "b"].
func listLine(key string, values []string) string {
	quoted := make([]string, len(values))
	for i, v := range values {
		quoted[i] = fmt.Sprintf("%q", v)
	}
	return fmt.Sprintf("%s = [%s]", key, strings.Join(quoted, ", "))
}

// lineEditor holds config.toml as lines, so a setting can be changed without
// re-encoding (and losing) the rest of the file.
type lineEditor struct {
	dir, path string
	old       string // the text as read, kept whole for an edit that adds to the end
	lines     []string
	// check says whether the edited text still loads, before it reaches the disk:
	// the configuration's own parse for config.toml, LoadGuard's checks for guard.toml.
	check func(text string) error
}

// openLines reads the configuration file in dir for editing.
func openLines(dir string) (*lineEditor, error) {
	path := filepath.Join(dir, FileName)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return &lineEditor{dir: dir, path: path, old: string(data), lines: strings.Split(string(data), "\n"),
		check: func(text string) error { _, err := parse(text, dir); return err }}, nil
}

// table returns the lines [start, end) that hold the settings of a space's table, or of
// the top of the file (before any table) when space is "". ok is false when the space
// has no table.
func (f *lineEditor) table(space string) (start, end int, ok bool) {
	start = 0
	if space != "" {
		start = -1
		for i, l := range f.lines {
			if t := strings.TrimSpace(l); t == "[spaces."+space+"]" || t == `[spaces."`+space+`"]` {
				start = i + 1
				break
			}
		}
		if start < 0 {
			return 0, 0, false
		}
	}
	for end = start; end < len(f.lines); end++ {
		if strings.HasPrefix(strings.TrimSpace(f.lines[end]), "[") {
			break
		}
	}
	return start, end, true
}

// find returns the line in [start, end) that sets key, or -1.
func (f *lineEditor) find(start, end int, key string) int {
	for i := start; i < end; i++ {
		t := strings.TrimSpace(f.lines[i])
		if rest, ok := strings.CutPrefix(t, key); ok && strings.HasPrefix(strings.TrimLeft(rest, " \t"), "=") {
			return i
		}
	}
	return -1
}

// setTop puts lines in place of a top-level setting (before any table), however many
// lines its value takes, or adds them, after the line that explains it (comment, when
// not empty), at the end of the top settings; nil takes the setting out, with the
// comment right above it when that one is ours ("# key: ..."). Everything else stays
// as it was.
func (f *lineEditor) setTop(key string, lines []string, comment string) {
	_, end, _ := f.table("")
	i := f.find(0, end, key)
	if i < 0 {
		if lines == nil {
			return
		}
		if comment != "" {
			lines = append([]string{comment}, lines...)
		}
		// After the last line that is not blank, so a file's trailing newline stays last.
		at := end
		for at > 0 && strings.TrimSpace(f.lines[at-1]) == "" {
			at--
		}
		f.insert(at, lines...)
		return
	}
	j := valueEnd(f.lines, i)
	if lines == nil && i > 0 && strings.HasPrefix(strings.TrimSpace(f.lines[i-1]), "# "+key+":") {
		i--
	}
	rest := append(slices.Clone(lines), f.lines[j:]...)
	f.lines = append(f.lines[:i], rest...)
}

// valueEnd is the line after the last one of the setting that starts on line i: an
// array may take several lines. It follows brackets outside strings and comments.
func valueEnd(lines []string, i int) int {
	depth := 0
	_, value, _ := strings.Cut(lines[i], "=")
	for n := i; n < len(lines); n++ {
		text := lines[n]
		if n == i {
			text = value
		}
		var quote byte
		for k := 0; k < len(text); k++ {
			c := text[k]
			switch {
			case quote != 0:
				if c == '\\' && quote == '"' {
					k++
				} else if c == quote {
					quote = 0
				}
			case c == '"' || c == '\'':
				quote = c
			case c == '#':
				k = len(text)
			case c == '[':
				depth++
			case c == ']':
				depth--
			}
		}
		if depth <= 0 {
			return n + 1
		}
	}
	return len(lines)
}

// insert puts lines before line at.
func (f *lineEditor) insert(at int, lines ...string) {
	f.lines = append(f.lines[:at], append(lines, f.lines[at:]...)...)
}

// save writes the edited lines back (see write).
func (f *lineEditor) save() error { return f.write(strings.Join(f.lines, "\n")) }

// write checks that text loads as the configuration and only then replaces the file
// with it, so a bad edit never reaches the disk, not even for a moment: the guard
// reads this file at every command.
func (f *lineEditor) write(text string) error {
	if err := f.check(text); err != nil {
		return fmt.Errorf("%s: %w", i18n.T(langOf(f.dir), "config.wouldbreak", f.path), err)
	}
	return writeAtomic(f.path, text)
}

// langOf is the language of the configuration in dir, for what an edit says: the
// system's when it does not load.
func langOf(dir string) string {
	if c, err := Load(dir); err == nil {
		return c.Language
	}
	return i18n.FromEnv()
}

// writeAtomic replaces a file in one step (write, then rename). When the path is a
// symlink, the file it points to is replaced and the link is kept.
// A variable so tests can see every text that reaches the disk.
var writeAtomic = func(path, text string) error {
	return paths.WriteAtomic(path, []byte(text), 0o600)
}
