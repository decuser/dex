// main.go
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	start := time.Now()
	opts := parseOptions()

	switch flag.NArg() {
	case 1:
		welcome([]string{flag.Arg(0)}, opts)
		tree := Scan(flag.Arg(0), opts)
		dups := tree.Duplicates()
		if !opts.Brief {
			fmt.Printf("Duplicates in %s: %d\n", flag.Arg(0), len(dups))
			for _, g := range dups {
				fmt.Printf("%s:\n", digestStr(g.Digest, opts.Verbose))
				for _, f := range g.Entries {
					fmt.Println(f.RelPath)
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
		result := Compare(src, dst, opts)
		if !opts.Brief {
			fmt.Printf("Duplicates in %s: %d\n", flag.Arg(0), len(srcDups))
			for _, g := range srcDups {
				fmt.Printf("%s:\n", digestStr(g.Digest, opts.Verbose))
				for _, f := range g.Entries {
					fmt.Println(f.RelPath)
				}
			}
			fmt.Printf("\nDuplicates in %s: %d\n", flag.Arg(1), len(dstDups))
			for _, g := range dstDups {
				fmt.Printf("%s:\n", digestStr(g.Digest, opts.Verbose))
				for _, f := range g.Entries {
					fmt.Println(f.RelPath)
				}
			}
			printCompareResults(result, opts)
		}
		compareSummary(src, dst, srcDups, dstDups, result)
		fmt.Printf("Completed in %.3fs\n", time.Since(start).Seconds())
	default:
		fmt.Fprintln(os.Stderr, "usage: dex [-a] [-r] [-f] [-b] [-v] <dir>")
		fmt.Fprintln(os.Stderr, "       dex [-a] [-r] [-f] [-b] [-v] <src> <dst>")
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
	if opts.Verbose {
		optList = append(optList, "verbose")
	}
	if opts.Debug {
		optList = append(optList, "debug")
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
	fmt.Printf("%d files analyzed\n", len(tree.Entries))
	fmt.Printf("Duplicates: %d %s in %d %s\n",
		dupCount, plural(dupCount, "file", "files"),
		len(dups), plural(len(dups), "group", "groups"))
}

func compareSummary(src, dst *Tree, srcDups, dstDups []DupGroup, result *CompareResult) {
	srcDupCount := 0
	for _, g := range srcDups {
		srcDupCount += len(g.Entries)
	}
	dstDupCount := 0
	for _, g := range dstDups {
		dstDupCount += len(g.Entries)
	}
	
	contentMatchFiles := 0
	for _, cm := range result.ContentMatch {
		contentMatchFiles += len(cm.SrcFiles) + len(cm.DstFiles)
	}
	
	fmt.Println("\nSummary:")
	fmt.Printf("%d files analyzed (%d in src, %d in dst)\n",
		len(src.Entries)+len(dst.Entries),
		len(src.Entries),
		len(dst.Entries))
	fmt.Printf("Duplicates: %d in src (%d groups), %d in dst (%d groups)\n",
		srcDupCount, len(srcDups),
		dstDupCount, len(dstDups))
	fmt.Printf("Exact matches: %d %s\n", len(result.ExactMatch), plural(len(result.ExactMatch), "file", "files"))
	fmt.Printf("Modified: %d %s\n", len(result.Modified), plural(len(result.Modified), "file", "files"))
	fmt.Printf("Same content, different path: %d %s (%d files)\n",
		len(result.ContentMatch), plural(len(result.ContentMatch), "group", "groups"),
		contentMatchFiles)
	fmt.Printf("Only in src: %d %s\n", len(result.OnlyInSrc), plural(len(result.OnlyInSrc), "file", "files"))
	fmt.Printf("Only in dst: %d %s\n", len(result.OnlyInDst), plural(len(result.OnlyInDst), "file", "files"))
}

func printCompareResults(result *CompareResult, opts Options) {
	fmt.Printf("\nExact matches: %d\n", len(result.ExactMatch))
	for _, p := range result.ExactMatch {
		fmt.Println(p.Src.RelPath)
	}
	fmt.Printf("\nModified: %d\n", len(result.Modified))
	for _, p := range result.Modified {
		fmt.Printf("%s src:%s dst:%s\n", p.Src.RelPath, digestStr(p.Src.Digest, opts.Verbose), digestStr(p.Dst.Digest, opts.Verbose))
	}
	fmt.Printf("\nSame content, different path: %d\n", len(result.ContentMatch))
	for _, cm := range result.ContentMatch {
		fmt.Printf("%s:\n", digestStr(cm.Digest, opts.Verbose))
		for _, e := range cm.SrcFiles {
			fmt.Printf("%s\n", e.FullPath)
		}
		for _, e := range cm.DstFiles {
			fmt.Printf("%s\n", e.FullPath)
		}
	}
	fmt.Printf("\nOnly in src: %d\n", len(result.OnlyInSrc))
	for _, e := range result.OnlyInSrc {
		fmt.Printf("%s %s\n", digestStr(e.Digest, opts.Verbose), e.RelPath)
	}
	fmt.Printf("\nOnly in dst: %d\n", len(result.OnlyInDst))
	for _, e := range result.OnlyInDst {
		fmt.Printf("%s %s\n", digestStr(e.Digest, opts.Verbose), e.RelPath)
	}
}


