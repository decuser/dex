// display.go
package main

import (
	"fmt"
	"strings"
)

func welcome(dirs []string, opts Options) {
	fmt.Printf("%s %s\n", appName, version)

	if len(dirs) == 1 {
		fmt.Printf("Analyzing duplicates: %s\n", dirs[0])
	} else {
		fmt.Printf("Comparing directories: %s -> %s\n", dirs[0], dirs[1])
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
	if opts.LongDigest {
		optList = append(optList, "long")
	}
	if opts.Debug {
		optList = append(optList, "debug")
	}
	if len(optList) > 0 {
		fmt.Printf("Options: %s\n", strings.Join(optList, ", "))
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
		fmt.Printf("%s src:%s dst:%s\n", p.Src.RelPath, digestStr(p.Src.Digest, opts.LongDigest), digestStr(p.Dst.Digest, opts.LongDigest))
	}
	fmt.Printf("\nSame content, different path: %d\n", len(result.ContentMatch))
	for _, cm := range result.ContentMatch {
		fmt.Printf("%s:\n", digestStr(cm.Digest, opts.LongDigest))
		for _, e := range cm.SrcFiles {
			fmt.Printf("src:%s\n", e.RelPath)
		}
		for _, e := range cm.DstFiles {
			fmt.Printf("dst:%s\n", e.RelPath)
		}
	}
	fmt.Printf("\nOnly in src: %d\n", len(result.OnlyInSrc))
	for _, e := range result.OnlyInSrc {
		fmt.Printf("%s %s\n", digestStr(e.Digest, opts.LongDigest), e.RelPath)
	}
	fmt.Printf("\nOnly in dst: %d\n", len(result.OnlyInDst))
	for _, e := range result.OnlyInDst {
		fmt.Printf("%s %s\n", digestStr(e.Digest, opts.LongDigest), e.RelPath)
	}
}

func printErrors(tree *Tree, label string) {
	if len(tree.Errors) > 0 {
		fmt.Printf("\nWarnings during %s scan:\n", label)
		for _, e := range tree.Errors {
			fmt.Printf("  %s\n", e)
		}
		fmt.Println()
	}
}

func digestStr(digest string, long bool) string {
	if long {
		return digest
	}
	return digest[:8]
}
