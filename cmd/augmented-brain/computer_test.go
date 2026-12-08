package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/icalvete/augmented-brain/internal/config"
)

func TestComputer(t *testing.T) {
	_, cfg := home(t)
	var out, errOut bytes.Buffer
	if code := run([]string{"computer"}, nil, &out, &errOut); code != 0 || !strings.Contains(out.String(), "augmented-brain computer name") {
		t.Fatalf("no name yet: %d\n%s%s", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := run([]string{"computer", "name", "Home PC"}, nil, &out, &errOut); code != 1 || config.MachineName(cfg) != "" {
		t.Errorf("a bad name: %d %q", code, config.MachineName(cfg))
	}
	if code := run([]string{"computer", "name", "casa-windows"}, nil, &out, &errOut); code != 0 || config.MachineName(cfg) != "casa-windows" {
		t.Fatalf("name: %d %q\n%s", code, config.MachineName(cfg), errOut.String())
	}
	out.Reset()
	if code := run([]string{"computer"}, nil, &out, &errOut); code != 0 || !strings.Contains(out.String(), "casa-windows") {
		t.Errorf("show: %d\n%s", code, out.String())
	}
	// Without shared notes kept with other computers there is no role to say, and no
	// computer to make the primary.
	if strings.Contains(out.String(), "primary") {
		t.Errorf("a role with no shared notes:\n%s", out.String())
	}
	errOut.Reset()
	if code := run([]string{"computer", "primary"}, nil, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "backup setup --shared") {
		t.Errorf("primary with no shared notes: %d %q", code, errOut.String())
	}
	for _, args := range [][]string{{"computer", "name"}, {"computer", "x"}, {"computer", "name", "a", "b"}, {"computer", "primary", "x"}} {
		errOut.Reset()
		if code := run(args, nil, &out, &errOut); code != 2 || !strings.Contains(errOut.String(), "computer name") {
			t.Errorf("%v: %d %q", args, code, errOut.String())
		}
	}
}
