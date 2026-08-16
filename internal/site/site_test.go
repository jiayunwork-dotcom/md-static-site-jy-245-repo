package site

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestBuildIncremental(t *testing.T) {
	base := t.TempDir()
	src := filepath.Join(base, "src")
	out := filepath.Join(base, "public")

	writeFile(t, filepath.Join(src, "a.md"), "# Page A\n\nHello **world**.")
	writeFile(t, filepath.Join(src, "sub", "b.md"), "## Page B\n\nMore text.")

	built, skipped, err := Build(src, out, false)
	if err != nil {
		t.Fatal(err)
	}
	if built != 2 || skipped != 0 {
		t.Fatalf("first build: built=%d skipped=%d, want 2/0", built, skipped)
	}
	aHTML, err := os.ReadFile(filepath.Join(out, "a.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(aHTML), "<title>Page A</title>") {
		t.Errorf("missing title in a.html: %s", aHTML)
	}
	if !strings.Contains(string(aHTML), "<strong>world</strong>") {
		t.Errorf("missing bold render in a.html: %s", aHTML)
	}

	// Second run with no changes -> everything skipped.
	built, skipped, err = Build(src, out, false)
	if err != nil {
		t.Fatal(err)
	}
	if built != 0 || skipped != 2 {
		t.Fatalf("second build: built=%d skipped=%d, want 0/2", built, skipped)
	}

	// Change a.md -> only it rebuilds.
	writeFile(t, filepath.Join(src, "a.md"), "# Page A v2\n\nChanged.")
	built, skipped, err = Build(src, out, false)
	if err != nil {
		t.Fatal(err)
	}
	if built != 1 || skipped != 1 {
		t.Fatalf("third build: built=%d skipped=%d, want 1/1", built, skipped)
	}

	// Remove b.md -> its output is cleaned up.
	os.Remove(filepath.Join(src, "sub", "b.md"))
	built, skipped, err = Build(src, out, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "sub", "b.html")); !os.IsNotExist(err) {
		t.Error("stale b.html should have been removed")
	}
	_ = built
	_ = skipped
}

func TestBuildClean(t *testing.T) {
	base := t.TempDir()
	src := filepath.Join(base, "src")
	out := filepath.Join(base, "public")
	writeFile(t, filepath.Join(src, "a.md"), "# A\n\nx.")

	Build(src, out, false)
	// Corrupt output then clean rebuild.
	os.WriteFile(filepath.Join(out, "a.html"), []byte("garbage"), 0o644)
	built, _, err := Build(src, out, true)
	if err != nil {
		t.Fatal(err)
	}
	if built != 1 {
		t.Fatalf("clean build: built=%d, want 1", built)
	}
	b, _ := os.ReadFile(filepath.Join(out, "a.html"))
	if strings.Contains(string(b), "garbage") {
		t.Error("clean build did not regenerate a.html")
	}
}

// TestNoRecursionOrLeak reproduces the real default usage (out is a subdir of
// src). A re-run must NOT re-ingest the generated output (no public/public
// nesting) and must NOT copy source code / logs into the published site.
func TestNoRecursionOrLeak(t *testing.T) {
	base := t.TempDir()
	out := filepath.Join(base, "public")
	writeFile(t, filepath.Join(base, "a.md"), "# A\n\nx.")
	writeFile(t, filepath.Join(base, "style.css"), "body{margin:0}")
	writeFile(t, filepath.Join(base, "main.go"), "package main")
	writeFile(t, filepath.Join(base, "build.log"), "noise")

	if _, _, err := Build(base, out, false); err != nil {
		t.Fatal(err)
	}
	if err := CopyAssets(base, out); err != nil {
		t.Fatal(err)
	}

	// Asset is published; source code and logs are NOT leaked.
	if _, err := os.Stat(filepath.Join(out, "style.css")); err != nil {
		t.Error("asset style.css not copied into output:", err)
	}
	for _, bad := range []string{"main.go", "build.log", "a.md"} {
		if _, err := os.Stat(filepath.Join(out, bad)); !os.IsNotExist(err) {
			t.Errorf("%s leaked into output (should not be copied)", bad)
		}
	}

	// Second run: output must not be re-ingested (no recursion / nesting).
	if _, _, err := Build(base, out, false); err != nil {
		t.Fatal(err)
	}
	if err := CopyAssets(base, out); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "public")); !os.IsNotExist(err) {
		t.Error("output directory was re-ingested into itself (recursion)")
	}
}

func TestTitleOfStripsAllHashes(t *testing.T) {
	if got := titleOf("## Section Title\n\nbody", "x.md"); got != "Section Title" {
		t.Fatalf("h2 title: got %q, want Section Title", got)
	}
	if got := titleOf("### Deep\n", "x.md"); got != "Deep" {
		t.Fatalf("h3 title: got %q, want Deep", got)
	}
}

func TestBuildRejectsCorruptState(t *testing.T) {
	base := t.TempDir()
	src := filepath.Join(base, "src")
	out := filepath.Join(base, "public")
	writeFile(t, filepath.Join(src, "a.md"), "# A\n\nx.")
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(out, ".buildstate.json"), "{not-json")
	if _, _, err := Build(src, out, false); err == nil {
		t.Fatal("corrupt build state should return an error")
	}
}

func TestBuildRemovesStaleHTML(t *testing.T) {
	base := t.TempDir()
	src := filepath.Join(base, "src")
	out := filepath.Join(base, "public")
	writeFile(t, filepath.Join(src, "keep.md"), "# Keep\n\nx.")
	writeFile(t, filepath.Join(src, "gone.md"), "# Gone\n\ny.")

	if _, _, err := Build(src, out, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "gone.html")); err != nil {
		t.Fatal(err)
	}

	os.Remove(filepath.Join(src, "gone.md"))
	if _, _, err := Build(src, out, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "gone.html")); !os.IsNotExist(err) {
		t.Fatal("stale gone.html should have been removed")
	}
	if _, err := os.Stat(filepath.Join(out, "keep.html")); err != nil {
		t.Fatal("keep.html should still exist:", err)
	}
}

func TestCopyAssetsPreservesContent(t *testing.T) {
	base := t.TempDir()
	src := filepath.Join(base, "src")
	out := filepath.Join(base, "public")
	css := "body{color:red}"
	writeFile(t, filepath.Join(src, "style.css"), css)
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := CopyAssets(src, out); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(out, "style.css"))
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != css {
		t.Fatalf("copied css: got %q, want %q", b, css)
	}
}
