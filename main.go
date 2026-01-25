// main.go
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

const (
	version = "0.1.0"
	appName = "dex"
)

func main() {
	start := time.Now()

	all := flag.Bool("a", false, "include hidden files")
	recurse := flag.Bool("r", false, "recurse subdirectories")
	fast := flag.Bool("f", false, "fast digest for large files")
	brief := flag.Bool("b", false, "brief output - summary only")
	flag.Parse()

	opts := Options{
		IncludeHidden: *all,
		Recurse: *recurse,
		FastDigest: *fast,
		Brief: *brief,
	}

	switch flag.NArg() {
	case 1:
		welcome([]string{flag.Arg(0)}, opts)
		tree := Scan(flag.Arg(0), opts)
		dups := tree.Duplicates()
		if !opts.Brief {
			fmt.Printf("Duplicates in %s:\n", flag.Arg(0))
			for _, g := range dups {
				for _, f := range g.Entries {
					fmt.Printf("%s %s\n", g.Digest, f.RelPath)
				}
			}
		}
		summary(tree, dups)
		fmt.Printf("Completed in %.3fs\n", time.Since(start).Seconds())
	case 2:
		welcome([]string{flag.Arg(0), flag.Arg(1)}, opts)
		src := Scan(flag.Arg(0), opts)
		dst := Scan(flag.Arg(1), opts)
		srcDups := src.Duplicates()
		dstDups := dst.Duplicates()
		
		if !opts.Brief {
			fmt.Printf("Duplicates in %s:\n", flag.Arg(0))
			for _, g := range srcDups {
				for _, f := range g.Entries {
					fmt.Printf("%s %s\n", g.Digest, f.RelPath)
				}
			}
			
			fmt.Printf("\nDuplicates in %s:\n", flag.Arg(1))
			for _, g := range dstDups {
				for _, f := range g.Entries {
					fmt.Printf("%s %s\n", g.Digest, f.RelPath)
				}
			}
			fmt.Println()
		}
		compareSummary(src, dst, srcDups, dstDups)
		fmt.Printf("Completed in %.3fs\n", time.Since(start).Seconds())
	default:
		fmt.Fprintln(os.Stderr, "usage: dex [-a] [-r] [-f] [-b] <dir>")
		fmt.Fprintln(os.Stderr, "       dex [-a] [-r] [-f] [-b] <src> <dst>")
		os.Exit(1)
	}
}

func welcome(dirs []string, opts Options) {
	fmt.Printf("%s %s\n", appName, version)
	
	if len(dirs) == 1 {
		fmt.Printf("Analyzing duplicates: %s\n", dirs[0])
	} else {
		fmt.Printf("Comparing directories: %s → %s\n", dirs[0], dirs[1])
	}
	
	var optList []string
	if opts.Recurse {
		optList = append(optList, "recurse")
	}
	if opts.IncludeHidden {
		optList = append(optList, "hidden")
	}
	if opts.FastDigest {
		optList = append(optList, "fast")
	}
	if opts.Brief {
		optList = append(optList, "brief")
	}
	
	if len(optList) > 0 {
		fmt.Printf("Options: %s", strings.Join(optList, ", "))
	} else {
		fmt.Println("Options: none")
	}
	fmt.Println()
}

func plural(n int, singular, plural string) string {
	if n == 1 {
		return singular
	}
	return plural
}

func summary(tree *Tree, dups []DupGroup) {
	dupCount := 0
	for _, g := range dups {
		dupCount += len(g.Entries)
	}
	fmt.Println("\nSummary:")
	fmt.Printf("%s: %d files analyzed, %d %s in %d %s\n",
		flag.Arg(0),
		len(tree.Entries),
		dupCount, plural(dupCount, "duplicate", "duplicates"),
		len(dups), plural(len(dups), "group", "groups"))
}

func compareSummary(src, dst *Tree, srcDups, dstDups []DupGroup) {
	srcDupCount := 0
	for _, g := range srcDups {
		srcDupCount += len(g.Entries)
	}
	dstDupCount := 0
	for _, g := range dstDups {
		dstDupCount += len(g.Entries)
	}
	
	fmt.Println("\nSummary:")
	fmt.Printf("%s: %d files analyzed, %d %s in %d %s\n",
		flag.Arg(0),
		len(src.Entries),
		srcDupCount, plural(srcDupCount, "duplicate", "duplicates"),
		len(srcDups), plural(len(srcDups), "group", "groups"))
	fmt.Printf("%s: %d files analyzed, %d %s in %d %s\n",
		flag.Arg(1),
		len(dst.Entries),
		dstDupCount, plural(dstDupCount, "duplicate", "duplicates"),
		len(dstDups), plural(len(dstDups), "group", "groups"))
}
