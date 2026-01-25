// options.go

package main

import (
	"flag"
)

const (
	appName = "dex"
	version = "0.2.0"
)

type Options struct {
	IncludeHidden bool
	Recurse       bool
	FastDigest    bool
	Brief         bool
	Verbose       bool
	Debug         bool
}

func parseOptions() Options {
	all := flag.Bool("a", false, "include hidden files")
	recurse := flag.Bool("r", false, "recurse subdirectories")
	fast := flag.Bool("f", false, "fast digest for large files")
	brief := flag.Bool("b", false, "brief output - summary only")
	verbose := flag.Bool("v", false, "show full digests")
	debug := flag.Bool("d", false, "debug output")
	flag.Parse()
	
	return Options{
		IncludeHidden: *all,
		Recurse:       *recurse,
		FastDigest:    *fast,
		Brief:         *brief,
		Verbose:       *verbose,
		Debug:	       *debug,
	}
}

func digestStr(digest string, verbose bool) string {
	if verbose {
		return digest
	}
	return digest[:8]
}
