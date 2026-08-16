// Command md-static-site renders a tree of Markdown files into a static HTML
// site, with incremental rebuilds and asset copying.
package main

import (
	"flag"
	"fmt"
	"os"

	"md-static-site/internal/site"
)

func main() {
	src := flag.String("src", ".", "source directory containing .md files")
	out := flag.String("out", "public", "output directory for the generated site")
	assets := flag.Bool("assets", true, "copy non-Markdown assets (images/css/js) to output")
	clean := flag.Bool("clean", false, "wipe the output directory before building")
	flag.Parse()

	built, skipped, err := site.Build(*src, *out, *clean)
	if err != nil {
		fatal("build: %v", err)
	}
	if *assets {
		if err := site.CopyAssets(*src, *out); err != nil {
			fatal("copy assets: %v", err)
		}
	}
	fmt.Printf("md-static-site: built %d, skipped %d (unchanged) -> %s\n", built, skipped, *out)
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "md-static-site: "+format+"\n", args...)
	os.Exit(1)
}
