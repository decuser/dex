// compare.go
package main

import (
	"fmt"
	"sort"
)

type FilePair struct {
    Src *FileEntry
    Dst *FileEntry
}

type ContentMatch struct {
    Digest   string
    SrcFiles []*FileEntry
    DstFiles []*FileEntry
}

type CompareResult struct {
    ExactMatch   []*FilePair
    Modified     []*FilePair
    ContentMatch []*ContentMatch
    OnlyInSrc    []*FileEntry
    OnlyInDst    []*FileEntry
}

func Compare(src, dst *Tree, opts Options) *CompareResult {
	result := &CompareResult{}
	matchedSrc := make(map[string]bool)
	matchedDst := make(map[string]bool)

	// Pass 1: path-based (exact match and modified)
	for relpath, srcEntry := range src.ByPath {
		if dstEntry, exists := dst.ByPath[relpath]; exists {
			if srcEntry.Digest == dstEntry.Digest {
				result.ExactMatch = append(result.ExactMatch, &FilePair{Src: srcEntry, Dst: dstEntry})
			} else {
				result.Modified = append(result.Modified, &FilePair{Src: srcEntry, Dst: dstEntry})
			}
			matchedSrc[relpath] = true
			matchedDst[relpath] = true
		}
	}

	// Pass 2: digest-based (same content, different path)
	for digest, srcEntries := range src.ByDigest {
		if dstEntries, exists := dst.ByDigest[digest]; exists {
			var unmatchedSrc []*FileEntry
			var unmatchedDst []*FileEntry

			for _, e := range srcEntries {
				if !matchedSrc[e.RelPath] {
					unmatchedSrc = append(unmatchedSrc, e)
				}
			}
			for _, e := range dstEntries {
				if !matchedDst[e.RelPath] {
					unmatchedDst = append(unmatchedDst, e)
				}
			}

			if len(unmatchedSrc) > 0 && len(unmatchedDst) > 0 {
				result.ContentMatch = append(result.ContentMatch, &ContentMatch{
					Digest:   digest,
					SrcFiles: unmatchedSrc,
					DstFiles: unmatchedDst,
				})
				for _, e := range unmatchedSrc {
					matchedSrc[e.RelPath] = true
				}
				for _, e := range unmatchedDst {
					matchedDst[e.RelPath] = true
				}
			}
		}
	}

	// Pass 3: leftovers
	for relpath, entry := range src.ByPath {
		if !matchedSrc[relpath] {
			result.OnlyInSrc = append(result.OnlyInSrc, entry)
		}
	}

	for relpath, entry := range dst.ByPath {
		if !matchedDst[relpath] {
			result.OnlyInDst = append(result.OnlyInDst, entry)
		}
	}

	// Sanity check
	if opts.Debug {
		srcAccounted := len(result.ExactMatch) + len(result.Modified) + len(result.OnlyInSrc)
		for _, cm := range result.ContentMatch {
			srcAccounted += len(cm.SrcFiles)
		}
		dstAccounted := len(result.ExactMatch) + len(result.Modified) + len(result.OnlyInDst)
		for _, cm := range result.ContentMatch {
			dstAccounted += len(cm.DstFiles)
		}
		if srcAccounted != len(src.Entries) {
			fmt.Printf("WARNING: src accounting mismatch: %d accounted, %d total\n", srcAccounted, len(src.Entries))
		}
		if dstAccounted != len(dst.Entries) {
			fmt.Printf("WARNING: dst accounting mismatch: %d accounted, %d total\n", dstAccounted, len(dst.Entries))
		}
	}

	// Sort results
	sort.Slice(result.ExactMatch, func(i, j int) bool {
		return result.ExactMatch[i].Src.RelPath < result.ExactMatch[j].Src.RelPath
	})
	sort.Slice(result.Modified, func(i, j int) bool {
		return result.Modified[i].Src.RelPath < result.Modified[j].Src.RelPath
	})
	sort.Slice(result.ContentMatch, func(i, j int) bool {
		return result.ContentMatch[i].Digest < result.ContentMatch[j].Digest
	})
	for _, cm := range result.ContentMatch {
		sort.Slice(cm.SrcFiles, func(i, j int) bool {
			return cm.SrcFiles[i].RelPath < cm.SrcFiles[j].RelPath
		})
		sort.Slice(cm.DstFiles, func(i, j int) bool {
			return cm.DstFiles[i].RelPath < cm.DstFiles[j].RelPath
		})
	}
	sort.Slice(result.OnlyInSrc, func(i, j int) bool {
		return result.OnlyInSrc[i].RelPath < result.OnlyInSrc[j].RelPath
	})
	sort.Slice(result.OnlyInDst, func(i, j int) bool {
		return result.OnlyInDst[i].RelPath < result.OnlyInDst[j].RelPath
	})
	return result
}
