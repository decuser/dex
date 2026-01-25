// dup.go
package main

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
	return dups
}


