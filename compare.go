// compare.go
package main

import "fmt"

func Compare(src, dst *Tree) {
	srcDups := src.Duplicates()
	dstDups := dst.Duplicates()
	
	fmt.Println("\nDuplicates in src:")
	for _, g := range srcDups {
		for _, f := range g.Entries {
			fmt.Printf("%s %s\n", g.Digest, f.RelPath)
		}
	}
	
	fmt.Println("\nDuplicates in dst:")
	for _, g := range dstDups {
		for _, f := range g.Entries {
			fmt.Printf("%s %s\n", g.Digest, f.RelPath)
		}
	}
}
