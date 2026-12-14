package scaffold

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestWiringRoundTrip (#296): for every shape of file gloss init adds to,
// taking the wiring out again gives back the bytes that were there before.
func TestWiringRoundTrip(t *testing.T) {
	files := map[string]struct {
		undo   func([]byte) ([]byte, bool)
		before []string
	}{
		".gitignore": {UnwireGitignore, []string{
			"node_modules/\n",
			"node_modules/",       // no final newline
			"node_modules/\n\n\n", // trailing blank lines
			"node_modules/\r\n",   // CRLF
			"# GlossMark is great\nbin/\n",
			".glossmark/viewer.html\nbin/\n", // one line already ignored
		}},
		"Makefile": {UnwireMakefile, []string{
			"all:\n\tgo build ./...\n",
			"all:\n\tgo build ./...", // no final newline
			"all:\n\tgo build ./...\n\n",
		}},
		"package.json": {UnwirePackageJSON, []string{
			"{\n  \"name\": \"x\",\n  \"scripts\": {\n    \"test\": \"jest\"\n  }\n}\n",
			"{\"scripts\": {\"test\": \"jest\"}}",
			"{\r\n  \"scripts\": {\r\n    \"test\": \"jest\"\r\n  }\r\n}\r\n",
		}},
	}
	for name, c := range files {
		for _, before := range c.before {
			root := t.TempDir()
			path := filepath.Join(root, name)
			if err := os.WriteFile(path, []byte(before), 0o644); err != nil {
				t.Fatal(err)
			}
			p, err := Make(root, Options{})
			if err != nil {
				t.Fatal(err)
			}
			if err := p.Apply(); err != nil {
				t.Fatal(err)
			}
			wired, _ := os.ReadFile(path)
			if string(wired) == before {
				t.Errorf("%s %q: init added nothing", name, before)
				continue
			}
			got, ok := c.undo(wired)
			if !ok || string(got) != before {
				t.Errorf("%s: unwire gave %q (changed %v), want %q\nwired: %q", name, got, ok, before, wired)
			}
			if again, ok := c.undo(got); ok || string(again) != before {
				t.Errorf("%s %q: a second unwire changed the file", name, before)
			}
		}
	}
}

// A new .gitignore and workflow are GlossMark's whole files: unwiring the
// first leaves nothing, and the second is recognised at any release pin.
func TestWiringCreatedFiles(t *testing.T) {
	root := t.TempDir()
	p, err := Make(root, Options{Version: "v9.9.9"})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Apply(); err != nil {
		t.Fatal(err)
	}
	gi, _ := os.ReadFile(filepath.Join(root, ".gitignore"))
	if out, ok := UnwireGitignore(gi); !ok || len(out) != 0 {
		t.Errorf("created .gitignore unwires to %q (changed %v)", out, ok)
	}
	wf, err := os.ReadFile(filepath.Join(root, WorkflowPath))
	if err != nil {
		t.Fatal(err)
	}
	if !IsWorkflow(wf) || !IsWorkflow([]byte(Workflow("v0.3.0"))) {
		t.Errorf("the generated workflow is not recognised:\n%s", wf)
	}
	for _, edited := range []string{
		strings.Replace(string(wf), "fail-on: HARD", "fail-on: SOFT", 1),
		string(wf) + "      - run: make test\n",
		strings.Replace(string(wf), "@v9.9.9", "@v9.9.9 # pinned", 1),
		strings.Replace(string(wf), "@v9.9.9", "@", 1),
	} {
		if IsWorkflow([]byte(edited)) {
			t.Errorf("an edited workflow is taken for the generated one:\n%s", edited)
		}
	}
}

// What a person changed or wrote themselves is not init's to remove, and
// the header releases up to v0.3 wrote still comes out.
func TestUnwireLeavesEdits(t *testing.T) {
	old := "bin/\n" + gitignoreHeaderV1 + "\n.glossmark/viewer.html\n.glossmark/views.js\n.glossmark/views.json\n.claude/settings.local.json\n"
	if out, ok := UnwireGitignore([]byte(old)); !ok || string(out) != "bin/\n" {
		t.Errorf("v1 block: %q (changed %v)", out, ok)
	}
	extra := "bin/\n\n" + GitignoreHeader + "\n.glossmark/viewer.html\n.glossmark/cache/\nlogs/\n"
	if out, ok := UnwireGitignore([]byte(extra)); !ok || string(out) != "bin/\n.glossmark/cache/\nlogs/\n" {
		t.Errorf("block with added lines: %q (changed %v)", out, ok)
	}
	for name, c := range map[string]struct {
		undo func([]byte) ([]byte, bool)
		in   string
	}{
		"hand-written ignore": {UnwireGitignore, ".glossmark/viewer.html\n"},
		"edited target":       {UnwireMakefile, "all:\n\n.PHONY: gloss\ngloss:\n\tgloss check --strict\n"},
		"own script":          {UnwirePackageJSON, "{\"scripts\": {\n    \"gloss\": \"gloss check\",\n    \"test\": \"jest\"}}"},
	} {
		if out, ok := c.undo([]byte(c.in)); ok || string(out) != c.in {
			t.Errorf("%s: changed to %q", name, out)
		}
	}
}

// An empty scripts block cannot take a line that ends in a comma: init
// says so instead of writing JSON that does not parse.
func TestEmptyScriptsBlockIsSkipped(t *testing.T) {
	for _, pkg := range []string{"{\"scripts\": {}}\n", "{\n  \"scripts\": {\n  }\n}\n", "{\"name\": \"x\"}\n"} {
		root := t.TempDir()
		path := filepath.Join(root, "package.json")
		if err := os.WriteFile(path, []byte(pkg), 0o644); err != nil {
			t.Fatal(err)
		}
		p, err := Make(root, Options{})
		if err != nil {
			t.Fatal(err)
		}
		if err := p.Apply(); err != nil {
			t.Fatal(err)
		}
		if got, _ := os.ReadFile(path); string(got) != pkg {
			t.Errorf("package.json %q rewritten to %q", pkg, got)
		}
	}
}
