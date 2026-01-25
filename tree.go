// tree.go
package main

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

var spinner = []rune{'|', '/', '-', '\\'}

type FileEntry struct {
	FullPath string
	RelPath  string
	Digest   string
}

type Tree struct {
	Root     string
	Entries  []*FileEntry
	ByPath   map[string]*FileEntry
	ByDigest map[string][]*FileEntry
	Errors   []string
}

func Scan(root string, opts Options) *Tree {

	t := &Tree{
		Root:     root,
		Entries:  make([]*FileEntry, 0),
		ByPath:   make(map[string]*FileEntry),
		ByDigest: make(map[string][]*FileEntry),
		Errors:   make([]string, 0),
	}

	count := 0

	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			t.Errors = append(t.Errors, fmt.Sprintf("%s: %v", path, err))
			return nil // continue walking
		}

		// skip hidden unless opts.IncludeHidden
		if !opts.IncludeHidden && d.Name()[0] == '.' && path != root {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// recurse?
		if d.IsDir() {
			if path != root && !opts.Recurse {
				return filepath.SkipDir
			}
			return nil
		}

		count++
		if count%100 == 0 {
			fmt.Printf("\r%c", spinner[(count/100)%4])
		}

		relPath, _ := filepath.Rel(root, path)

		var digest string
		var hashErr error
		if opts.FastDigest {
			digest, hashErr = shallowHashFile(path)
		} else {
			digest, hashErr = hashFile(path)
		}
		if hashErr != nil {
			t.Errors = append(t.Errors, fmt.Sprintf("%s: %v", path, hashErr))
			return nil // continue walking
		}

		entry := &FileEntry{
			FullPath: path,
			RelPath:  relPath,
			Digest:   digest,
		}
		t.Entries = append(t.Entries, entry)
		t.ByPath[relPath] = entry
		t.ByDigest[digest] = append(t.ByDigest[digest], entry)
		return nil
	})
	fmt.Print("\r \r") // clear spinner
	return t
}

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha1.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}

func shallowHashFile(path string) (string, error) {
	const sampleSize = 1024 * 1024
	const threshold = 10 * 1024 * 1024

	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}

	if info.Size() <= threshold {
		return hashFile(path)
	}

	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha1.New()
	h.Write([]byte(fmt.Sprintf("%d", info.Size())))

	buf := make([]byte, sampleSize)
	n, err := f.Read(buf)
	if err != nil {
		return "", err
	}
	h.Write(buf[:n])

	_, err = f.Seek(-sampleSize, io.SeekEnd)
	if err != nil {
		return "", err
	}
	n, err = f.Read(buf)
	if err != nil {
		return "", err
	}
	h.Write(buf[:n])

	return hex.EncodeToString(h.Sum(nil)), nil
}
