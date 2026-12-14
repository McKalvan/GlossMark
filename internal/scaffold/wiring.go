package scaffold

import (
	"fmt"
	"strings"
)

// The wiring gloss init adds to files that are not GlossMark's (#296). Each
// piece is written from a constant here and removed by the Unwire function
// beside it, so gloss strip takes out exactly what gloss init put in and a
// line somebody edited afterwards stays where it is.

// gitignoreHeaderV1 is the comment line releases up to v0.3 wrote, straight
// after the file's last line. GitignoreHeader is written after one blank line
// instead, which is what lets UnwireGitignore tell a file that ended in a
// newline from one that did not and restore either byte for byte.
const (
	gitignoreHeaderV1 = "# GlossMark: the viewer is generated, settings.local.json is per machine; graph.jsonl and ledger.jsonl are committed"
	GitignoreHeader   = gitignoreHeaderV1 + " (gloss strip removes these lines)"
)

// GitignoreLines are the paths gloss init ignores: the generated viewer, and
// the per-machine hook file gloss hook install writes when PATH does not
// find gloss. The graph and the ledger are committed.
var GitignoreLines = []string{".glossmark/viewer.html", ".glossmark/views.js", ".glossmark/views.json", ".claude/settings.local.json"}

// MakefileTarget is appended to a Makefile that has no gloss target.
const MakefileTarget = "\n.PHONY: gloss\ngloss: ## lint markers and refresh the committed graph\n\tgloss check\n\tgloss build -q\n"

// PackageScript is the line inserted after packageAnchor in package.json.
const (
	PackageScript = `    "gloss": "gloss check && gloss build -q",`
	packageAnchor = `"scripts": {`
)

// WorkflowPath is the workflow gloss init creates at the git root.
const WorkflowPath = ".github/workflows/gloss.yml"

const workflowFormat = `# GlossMark: lint markers, report drift, and comment the per-view impact on PRs.
name: gloss
on: [pull_request, push]
permissions: { contents: read, pull-requests: write }
jobs:
  gloss:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with: { fetch-depth: 0 }
      - uses: mckalvan/glossmark@%s
        with: { fail-on: HARD, coverage-fail-under: current }
`

// Workflow is the content of WorkflowPath pinned to one release.
func Workflow(version string) string { return fmt.Sprintf(workflowFormat, version) }

// IsWorkflow reports whether b is the workflow gloss init writes, at any
// release pin, with nothing added, removed or changed.
func IsWorkflow(b []byte) bool {
	pre, post, _ := strings.Cut(workflowFormat, "%s")
	s := string(b)
	if len(s) <= len(pre)+len(post) || !strings.HasPrefix(s, pre) || !strings.HasSuffix(s, post) {
		return false
	}
	return !strings.ContainsAny(s[len(pre):len(s)-len(post)], " \t\r\n")
}

// gitignoreBlock is what gloss init adds to .gitignore. first is true when
// the file is new or empty, where no separating blank line is written.
func gitignoreBlock(lines []string, first bool) string {
	block := GitignoreHeader + "\n" + strings.Join(lines, "\n") + "\n"
	if first {
		return block
	}
	return "\n" + block
}

// UnwireGitignore removes the block gloss init added: the header line and
// the ignore lines that follow it, with the blank line init put before it.
// A file that had no final newline gets it back that way. Lines added to the
// block by hand, and .glossmark lines written without the header, stay.
func UnwireGitignore(b []byte) ([]byte, bool) {
	lines := strings.SplitAfter(string(b), "\n")
	known := map[string]bool{}
	for _, l := range GitignoreLines {
		known[l] = true
	}
	for i, l := range lines {
		h := strings.TrimSuffix(l, "\n")
		if h != GitignoreHeader && h != gitignoreHeaderV1 {
			continue
		}
		j := i + 1
		for j < len(lines) && known[strings.TrimSuffix(lines[j], "\n")] {
			j++
		}
		head := lines[:i:i]
		if h == GitignoreHeader && i > 0 {
			if lines[i-1] == "\n" {
				head = head[:i-1]
			} else {
				// The newline before the header is init's: the file ended
				// without one.
				head[i-1] = strings.TrimSuffix(head[i-1], "\n")
			}
		}
		return []byte(strings.Join(append(head, lines[j:]...), "")), true
	}
	return b, false
}

// UnwireMakefile removes the gloss target exactly as gloss init appended it.
// A target that was edited, or written by hand, is not a match.
func UnwireMakefile(b []byte) ([]byte, bool) {
	s := string(b)
	i := strings.Index(s, MakefileTarget)
	if i < 0 {
		return b, false
	}
	return []byte(s[:i] + s[i+len(MakefileTarget):]), true
}

// UnwirePackageJSON removes the gloss script line exactly as gloss init
// inserted it, straight after the opening of the scripts block.
func UnwirePackageJSON(b []byte) ([]byte, bool) {
	s := string(b)
	inserted := packageAnchor + "\n" + PackageScript
	i := strings.Index(s, inserted)
	if i < 0 {
		return b, false
	}
	return []byte(s[:i+len(packageAnchor)] + s[i+len(inserted):]), true
}

// scriptsTakeALine reports whether package.json has a scripts block whose
// first entry follows the opening brace, so a line ending in a comma can go
// in front of it. An empty block would be left with a trailing comma.
func scriptsTakeALine(pkg string) bool {
	i := strings.Index(pkg, packageAnchor)
	if i < 0 {
		return false
	}
	return strings.HasPrefix(strings.TrimLeft(pkg[i+len(packageAnchor):], " \t\r\n"), `"`)
}
