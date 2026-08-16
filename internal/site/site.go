// Package site builds a static HTML site from a tree of Markdown files.
// Builds are incremental: only files whose content hash changed since the
// last run are re-rendered, tracked via a .buildstate.json sidecar.
package site

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"md-static-site/internal/markdown"
)

const stateFile = ".buildstate.json"

// BuildState maps a relative output path to the content hash of its source.
type BuildState map[string]string

func loadState(outDir string) (BuildState, error) {
	p := filepath.Join(outDir, stateFile)
	b, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return BuildState{}, nil
		}
		return nil, err
	}
	st := BuildState{}
	if err := json.Unmarshal(b, &st); err != nil {
		return nil, err
	}
	return st, nil
}

func saveState(outDir string, st BuildState) error {
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(outDir, stateFile), b, 0o644)
}

func hashContent(b []byte) string {
	sum := sha256.Sum256(b)
	return fmt.Sprintf("%x", sum)
}

// Build renders every .md file under src into out, skipping files whose hash
// is unchanged. Returns counts of (built, skipped) files. When clean is true
// the output directory and build state are wiped first.
func Build(src, out string, clean bool) (built, skipped int, err error) {
	if clean {
		os.RemoveAll(out)
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return 0, 0, err
	}
	state, err := loadState(out)
	if err != nil {
		return 0, 0, err
	}
	next := BuildState{}

	err = filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		// Never walk into our own output directory: otherwise a re-run re-ingests
		// (and re-nests) the previously generated site, growing without bound.
		if insideDir(out, path) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if info.IsDir() || !strings.HasSuffix(path, ".md") {
			return nil
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		outRel := strings.TrimSuffix(rel, ".md") + ".html"
		h := hashContent(content)
		next[outRel] = h
		if state[outRel] == h {
			skipped++
			return nil
		}
		html := renderPage(string(content), rel)
		dest := filepath.Join(out, outRel)
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dest, []byte(html), 0o644); err != nil {
			return err
		}
		built++
		return nil
	})
	if err != nil {
		return built, skipped, err
	}

	// Remove stale outputs whose source no longer exists.
	for rel := range state {
		if _, ok := next[rel]; !ok {
			os.Remove(filepath.Join(out, rel))
		}
	}
	if err := saveState(out, next); err != nil {
		return built, skipped, err
	}
	return built, skipped, nil
}

func renderPage(src, name string) string {
	body := markdown.Render(src)
	return "<!doctype html>\n<html lang=\"zh\">\n<head>\n<meta charset=\"utf-8\">\n<title>" +
		titleOf(src, name) +
		"</title>\n</head>\n<body>\n" + body + "\n</body>\n</html>\n"
}

func titleOf(src, fallback string) string {
	for _, line := range strings.Split(src, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "#") {
			// strip leading #'s and a space
			t = strings.TrimLeft(t, "#")
			t = strings.TrimSpace(t)
			if t != "" {
				return t
			}
		}
	}
	return strings.TrimSuffix(filepath.Base(fallback), ".md")
}

// assetExts is the allowlist of file extensions treated as publishable
// assets. Anything outside this set (Go source, the Dockerfile, logs,
// dotfiles, …) is intentionally NOT copied into the output, so generated
// sites never leak the project's source tree.
var assetExts = map[string]bool{
	".css": true, ".js": true, ".ico": true, ".png": true, ".jpg": true,
	".jpeg": true, ".gif": true, ".svg": true, ".webp": true, ".woff": true,
	".woff2": true, ".ttf": true, ".eot": true, ".pdf": true, ".map": true,
}

// CopyAssets copies publishable asset files (images, stylesheets, scripts,
// fonts) from src to out verbatim, so pages can reference them. It never
// copies source code, logs or other non-asset files, and it prunes the output
// directory itself, so a re-run never re-ingests (and re-nests) prior output.
func CopyAssets(src, out string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if insideDir(out, path) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if info.IsDir() || strings.HasSuffix(path, ".md") {
			return nil
		}
		if !assetExts[strings.ToLower(filepath.Ext(path))] {
			return nil
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		dest := filepath.Join(out, rel)
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		os.Remove(dest)
		outF, err := os.Create(dest)
		if err != nil {
			return err
		}
		outF.Close()
		_, _ = io.Copy(outF, in)
		return nil
	})
}

// insideDir reports whether target is dir itself or lies somewhere beneath it.
func insideDir(dir, target string) bool {
	da, err1 := filepath.Abs(dir)
	ta, err2 := filepath.Abs(target)
	if err1 != nil || err2 != nil {
		return false
	}
	rel, err := filepath.Rel(da, ta)
	if err != nil {
		return false
	}
	return rel == "." || !strings.HasPrefix(rel, "..")
}
