// dup.go
package main

import (
	"sort"
)


type DupGroup struct {
	Digest  string
	Entries []*FileEntry
}

func (t *Tree) Duplicates() []DupGroup {
	var dups []DupGroup
	for digest, entries := range t.ByDigest {
		if len(entries) > 1 {
			dups = append(dups, DupGroup{
				Digest:  digest,
				Entries: entries,
			})
		}
	}
	sort.Slice(dups, func(i, j int) bool {
		return dups[i].Digest < dups[j].Digest
	})

	for _, g := range dups {
		sort.Slice(g.Entries, func(i, j int) bool {
			return g.Entries[i].RelPath < g.Entries[j].RelPath
		})
	}

	return dups
}


