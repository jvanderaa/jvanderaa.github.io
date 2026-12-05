// Package callouts checks the HTML the site's callout render hook produces
// (layouts/_default/_markup/render-blockquote-alert.html).
//
// The test copies the parts of the site Hugo needs into a temporary folder,
// adds one fixture post with every callout variant, builds it, and checks the
// generated HTML: which callouts are collapsible, which start open, and that
// each box has the right type, header, label and body. It checks markup, not
// looks (colors, spacing and the chevron animation need a browser).
//
// Run from the repository root:
//
//	go test ./tests/callouts/
//
// It needs the hugo binary on PATH and is skipped when hugo isn't found.
package callouts

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// sep is a paragraph written between fixture callouts so the built HTML can
// be split back into one chunk per case.
const sep = "zzcalloutsep"

// allTypes is every type the hugo-admonitions module defines, with the label
// its English translation gives. The render hook must know all of them; an
// unknown type would fall back to note.
var allTypes = map[string]string{
	"abstract": "Abstract", "caution": "Caution", "code": "Code", "conclusion": "Conclusion",
	"danger": "Danger", "error": "Error", "example": "Example", "experiment": "Experiment",
	"goal": "Goal", "idea": "Idea", "important": "Important", "info": "Info",
	"memo": "Memo", "note": "Note", "notify": "Notification", "question": "Question",
	"quote": "Quote", "success": "Success", "task": "Task", "tip": "Tip",
	"warning": "Warning",
}

type want struct {
	opener    string // exact opening tag of the callout's outer element
	label     string // text of the label chip; "" means no header row at all
	title     string // text of the title; "" means no title element
	chevron   bool   // collapsible callouts show a chevron
	bodyHas   string // a fragment the body must contain
	noCallout bool   // a plain blockquote: no callout markup at all
}

type tc struct {
	name     string
	markdown string
	want     want
}

func cases() []tc {
	list := []tc{
		{"collapsed (-) starts closed", "> [!NOTE]- Collapsed note\n> Body of the collapsed note.",
			want{opener: `<details class="callout callout--note">`, label: "Note", title: "Collapsed note", chevron: true, bodyHas: "Body of the collapsed note."}},
		{"open (+) starts open", "> [!EXAMPLE]+ Open example\n> ```bash\n> uv sync\n> ```",
			want{opener: `<details class="callout callout--example" open>`, label: "Example", title: "Open example", chevron: true, bodyHas: `code-block-wrapper`}},
		{"static callout is not collapsible", "> [!WARNING] Static warning\n> Body of the warning with `inline code` and a [link](https://example.com).",
			want{opener: `<div role="note" class="callout callout--warning">`, label: "Warning", title: "Static warning", bodyHas: "<code>inline code</code>"}},
		{"untitled shows only the label", "> [!NOTE]\n> Untitled body.",
			want{opener: `<div role="note" class="callout callout--note callout--untitled">`, label: "Note", bodyHas: "Untitled body."}},
		{"headless has no header row", "> [!TIP] \"\"\n> Headless body.",
			want{opener: `<div role="note" class="callout callout--tip callout--headless">`, bodyHas: "Headless body."}},
		{"headless with a sign stays static", "> [!TIP]- \"\"\n> Headless folded body.",
			want{opener: `<div role="note" class="callout callout--tip callout--headless">`, bodyHas: "Headless folded body."}},
		{"unknown type falls back to note", "> [!BOGUS] Unknown type\n> Fallback body.",
			want{opener: `<div role="note" class="callout callout--note">`, label: "Note", title: "Unknown type", bodyHas: "Fallback body."}},
		{"collapsed callout with lists", "> [!INFO]- List inside\n> - one\n> - two",
			want{opener: `<details class="callout callout--info">`, label: "Info", title: "List inside", chevron: true, bodyHas: "<li>two</li>"}},
		{"plain blockquote is untouched", "> Just a quote.",
			want{noCallout: true, bodyHas: "<blockquote>"}},
	}
	for typ, label := range allTypes {
		list = append(list, tc{
			"type " + typ,
			fmt.Sprintf("> [!%s] Type %s\n> Body.", strings.ToUpper(typ), typ),
			want{opener: fmt.Sprintf(`<div role="note" class="callout callout--%s">`, typ), label: label, title: "Type " + typ, bodyHas: "Body."},
		})
	}
	return list
}

func TestCalloutRendering(t *testing.T) {
	hugo, err := exec.LookPath("hugo")
	if err != nil {
		t.Skip("hugo not found on PATH")
	}
	root := repoRoot(t)
	site := t.TempDir()
	for _, p := range []string{"config", "layouts", "assets", "data", "archetypes", "go.mod", "go.sum"} {
		copyPath(t, filepath.Join(root, p), filepath.Join(site, p))
	}

	list := cases()
	var md strings.Builder
	md.WriteString("---\ntitle: Callout fixture\ndate: 2026-01-01\nslug: callout-fixture\nsummary: fixture\n---\n\nIntro.\n\n<!-- more -->\n\n" + sep + "\n\n")
	for _, c := range list {
		md.WriteString(c.markdown + "\n\n" + sep + "\n\n")
	}
	post := filepath.Join(site, "content", "posts", "callout-fixture", "index.md")
	if err := os.MkdirAll(filepath.Dir(post), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(post, []byte(md.String()), 0o644); err != nil {
		t.Fatal(err)
	}

	public := filepath.Join(site, "public")
	cmd := exec.Command(hugo, "--quiet", "--source", site, "--destination", public, "--baseURL", "http://example.test/")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("hugo build failed: %v\n%s", err, out)
	}
	html, err := os.ReadFile(filepath.Join(public, "callout-fixture", "index.html"))
	if err != nil {
		t.Fatalf("fixture page not built: %v", err)
	}
	page := string(html)

	chunks := strings.Split(page, "<p>"+sep+"</p>")
	if len(chunks) != len(list)+2 {
		t.Fatalf("expected %d chunks between separators, got %d (did the separator paragraph change?)", len(list)+2, len(chunks))
	}

	t.Run("stylesheet linked once", func(t *testing.T) {
		n := len(regexp.MustCompile(`<link rel="stylesheet" href="/callouts/callouts\.min\.[0-9a-f]+\.css"`).FindAllString(page, -1))
		if n != 1 {
			t.Errorf("callout stylesheet linked %d times, want 1", n)
		}
		if strings.Contains(page, "admonitions.css") {
			t.Error("the hugo-admonitions stylesheet is still linked")
		}
	})

	for i, c := range list {
		chunk := chunks[i+1]
		t.Run(c.name, func(t *testing.T) { check(t, chunk, c.want) })
	}
}

func check(t *testing.T, chunk string, w want) {
	t.Helper()
	if !strings.Contains(chunk, w.bodyHas) {
		t.Errorf("body missing %q in:\n%s", w.bodyHas, chunk)
	}
	if w.noCallout {
		if strings.Contains(chunk, `class="callout`) {
			t.Errorf("plain blockquote rendered as a callout:\n%s", chunk)
		}
		return
	}

	start := strings.Index(chunk, `<details class="callout`)
	if s := strings.Index(chunk, `<div role="note" class="callout`); start < 0 || (s >= 0 && s < start) {
		start = s
	}
	if start < 0 {
		t.Fatalf("no callout element in:\n%s", chunk)
	}
	opener := chunk[start : start+strings.Index(chunk[start:], ">")+1]
	if opener != w.opener {
		t.Errorf("opening tag\n got: %s\nwant: %s", opener, w.opener)
	}

	collapsible := strings.HasPrefix(w.opener, "<details")
	if collapsible && !strings.Contains(chunk, `<summary class="callout__head">`) {
		t.Error("collapsible callout has no <summary> header; reading-agenda.js relies on it")
	}

	label := regexp.MustCompile(`<span class="callout__label"><svg class="callout__icon"[^>]*>.*?</svg><span>([^<]*)</span></span>`).FindStringSubmatch(chunk)
	switch {
	case w.label == "" && strings.Contains(chunk, "callout__head"):
		t.Error("expected no header row")
	case w.label == "":
	case label == nil:
		t.Errorf("no label chip with an icon, want %q", w.label)
	case label[1] != w.label:
		t.Errorf("label %q, want %q", label[1], w.label)
	}

	title := regexp.MustCompile(`<span class="callout__title">([^<]*)</span>`).FindStringSubmatch(chunk)
	switch {
	case w.title == "" && title != nil:
		t.Errorf("unexpected title %q", title[1])
	case w.title != "" && title == nil:
		t.Errorf("no title, want %q", w.title)
	case w.title != "" && title[1] != w.title:
		t.Errorf("title %q, want %q", title[1], w.title)
	}

	if has := strings.Contains(chunk, `class="callout__chevron"`); has != w.chevron {
		t.Errorf("chevron present = %v, want %v", has, w.chevron)
	}
	if !strings.Contains(chunk, `<div class="callout__body">`) {
		t.Error("no callout__body element")
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found above the test folder")
		}
		dir = parent
	}
}

func copyPath(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("copy %s: %v", src, err)
	}
}
