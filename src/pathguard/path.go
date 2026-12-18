// Package pathguard validates paths supplied by the UI. It rejects symlinks as
// well as lexical traversal; the UI has no operation that creates symlinks.
package pathguard

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

func Relative(name string) error {
	if name == "" || !filepath.IsLocal(name) || strings.ContainsAny(name, "\\:") || filepath.ToSlash(filepath.Clean(name)) != name {
		return errors.New("invalid relative path")
	}
	for _, part := range strings.Split(name, "/") {
		// Windows strips trailing dots and spaces from path components. Reject
		// these aliases on every platform so a validated name is portable.
		if part != "." && strings.TrimRight(part, ". ") != part {
			return errors.New("invalid relative path")
		}
	}
	return nil
}

func Component(name string) error {
	if err := Relative(name); err != nil {
		return err
	}
	if name == "." || strings.ContainsAny(name, "/,") {
		return errors.New("invalid path component")
	}
	return nil
}

// Join requires a clean relative path and refuses every existing symlink below
// the trusted base, including a symlink at the final destination.
func Join(base, name string) (string, error) {
	if err := Relative(name); err != nil {
		return "", err
	}
	current := base
	for _, part := range strings.Split(name, "/") {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return "", err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("symlink paths are not allowed")
		}
	}
	return filepath.Join(base, filepath.FromSlash(name)), nil
}
