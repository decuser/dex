// options.go

package main

import (
	"flag"
	"fmt"
	"os"
)

const (
	appName = "dex"
)

var version = "dev" // replaced at link time

type Options struct {
	IncludeHidden bool
	Recurse       bool
	FastDigest    bool
	Brief         bool
	LongDigest    bool
	Debug         bool
	Version       bool
}

func parseOptions() Options {
	all := flag.Bool("a", false, "include hidden files")
	recurse := flag.Bool("r", false, "recurse subdirectories")
	fast := flag.Bool("f", false, "fast digest for large files")
	brief := flag.Bool("b", false, "brief output - summary only")
	long := flag.Bool("l", false, "show full digests")
	debug := flag.Bool("d", false, "debug output")
	showVersion := flag.Bool("v", false, "show version and exit")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: dex [options] <dir>")
		fmt.Fprintln(os.Stderr, "       dex [options] <src> <dst>")
		fmt.Fprintln(os.Stderr, "")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *showVersion {
		fmt.Printf("%s %s\n", appName, version)
		os.Exit(0)
	}

	return Options{
		IncludeHidden: *all,
		Recurse:       *recurse,
		FastDigest:    *fast,
		Brief:         *brief,
		LongDigest:    *long,
		Debug:         *debug,
		Version:       *showVersion,
	}
}
