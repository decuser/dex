// main.go
package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	start := time.Now()
	opts := parseOptions()

	switch flag.NArg() {
	case 1:
		welcome([]string{flag.Arg(0)}, opts)
		tree := Scan(flag.Arg(0), opts)
		printErrors(tree, flag.Arg(0))
		dups := tree.Duplicates()
		if !opts.Brief {
			fmt.Printf("Duplicates in %s: %d\n", flag.Arg(0), len(dups))
			for _, g := range dups {
				fmt.Printf("%s:\n", digestStr(g.Digest, opts.LongDigest))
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
		printErrors(src, flag.Arg(0))
		dst := Scan(flag.Arg(1), opts)
		printErrors(dst, flag.Arg(1))
		srcDups := src.Duplicates()
		dstDups := dst.Duplicates()
		result := Compare(src, dst, opts)
		if !opts.Brief {
			fmt.Printf("Duplicates in %s: %d\n", flag.Arg(0), len(srcDups))
			for _, g := range srcDups {
				fmt.Printf("%s:\n", digestStr(g.Digest, opts.LongDigest))
				for _, f := range g.Entries {
					fmt.Println(f.RelPath)
				}
			}
			fmt.Printf("\nDuplicates in %s: %d\n", flag.Arg(1), len(dstDups))
			for _, g := range dstDups {
				fmt.Printf("%s:\n", digestStr(g.Digest, opts.LongDigest))
				for _, f := range g.Entries {
					fmt.Println(f.RelPath)
				}
			}
			printCompareResults(result, opts)
		}
		compareSummary(src, dst, srcDups, dstDups, result)
		fmt.Printf("Completed in %.3fs\n", time.Since(start).Seconds())
	default:
		fmt.Fprintln(os.Stderr, "usage: dex [-a] [-r] [-f] [-b] [-l] [-v] <dir>")
		fmt.Fprintln(os.Stderr, "       dex [-a] [-r] [-f] [-b] [-l] [-v] <src> <dst>")
		os.Exit(1)
	}
}
