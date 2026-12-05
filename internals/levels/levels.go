// Package levels adds .level files to a benchmark folder.
package levels

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Extension is the file extension of level files.
const Extension = ".level"

// Result describes what Add did. Each entry is a human-readable message.
type Result struct {
	Added   []string
	Skipped []string
	Errors  []string
}

// Add copies the .level files found at paths into dest. A path is either a
// .level file or a folder; a folder contributes the .level files directly in
// it, or in all its subfolders when recursive is set. A level whose file name
// already exists in dest is skipped. Invalid paths are reported in the result
// and do not stop the remaining paths from being added.
func Add(dest string, paths []string, recursive bool) Result {
	var res Result
	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			if os.IsNotExist(err) {
				res.Errors = append(res.Errors, fmt.Sprintf("%s: path does not exist", p))
			} else {
				res.Errors = append(res.Errors, fmt.Sprintf("%s: %v", p, err))
			}
			continue
		}
		if !info.IsDir() {
			if !isLevel(p) {
				res.Errors = append(res.Errors, fmt.Sprintf("%s: not a %s file", p, Extension))
				continue
			}
			addFile(dest, p, &res)
			continue
		}
		files, err := collect(p, recursive)
		if err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: %v", p, err))
			continue
		}
		if len(files) == 0 {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: no %s files found", p, Extension))
			continue
		}
		for _, f := range files {
			addFile(dest, f, &res)
		}
	}
	return res
}

func isLevel(p string) bool {
	return strings.HasSuffix(strings.ToLower(p), Extension)
}

func collect(dir string, recursive bool) ([]string, error) {
	var files []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != dir && !recursive {
				return filepath.SkipDir
			}
			return nil
		}
		if isLevel(p) {
			files = append(files, p)
		}
		return nil
	})
	return files, err
}

func addFile(dest, src string, res *Result) {
	name := filepath.Base(src)
	target := filepath.Join(dest, name)
	if _, err := os.Stat(target); err == nil {
		res.Skipped = append(res.Skipped, fmt.Sprintf("%s: skipped, %s already exists in the benchmark", src, name))
		return
	}
	if err := copyFile(src, target); err != nil {
		res.Errors = append(res.Errors, fmt.Sprintf("%s: %v", src, err))
		return
	}
	res.Added = append(res.Added, name)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(dst)
		return err
	}
	return out.Close()
}
