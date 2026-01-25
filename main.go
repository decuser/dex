// main.go
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	all := flag.Bool("a", false, "include hidden files")
	recurse := flag.Bool("r", false, "recurse subdirectories")
	fast := flag.Bool("f", false, "fast digest for large files")
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "usage: dex [-a] [-r] [-f] <dir>")
		os.Exit(1)
	}

	opts := ScanOptions{
		IncludeHidden: *all,
		Recurse: *recurse,
		FastDigest: *fast,
	}
	tree := Scan(flag.Arg(0), opts)
	fmt.Printf("%d files found\n", len(tree.Entries))
	dups := tree.Duplicates()
	for _, g := range dups {
		for _, f := range g.Entries {
			fmt.Printf("%s %s\n", g.Digest, f.RelPath)
		}
	}
}
