package workspace

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

var ErrStorage = errors.New("workspace: unsafe writable storage")

// CheckTempParent allows a common system temp directory, but never a
// directory inside the original. Check before allocating even a scratch name.
func CheckTempParent(source, parent string) error {
	return checkStorage(source, parent, false)
}

// CheckCache requires disjoint trees. The tool chooses cache entry names,
// unlike a random, separately allocated scratch directory.
func CheckCache(source, cache string) error {
	return checkStorage(source, cache, true)
}

// ResolveSource resolves links before cleaning "..". Verify that the
// resulting absolute path identifies the exact directory the caller opened.
func ResolveSource(source string) (string, error) {
	physical, err := filepath.EvalSymlinks(source)
	if err != nil {
		return "", ErrStorage
	}
	abs, err := filepath.Abs(physical)
	if err != nil {
		return "", ErrStorage
	}
	original, err := os.Stat(source)
	if err != nil || !original.IsDir() {
		return "", ErrStorage
	}
	resolved, err := os.Stat(abs)
	if err != nil || !os.SameFile(original, resolved) {
		return "", ErrStorage
	}
	return abs, nil
}

func checkStorage(source, dest string, disjoint bool) error {
	if !filepath.IsAbs(dest) || strings.Contains("/"+filepath.ToSlash(dest)+"/", "/../") {
		return ErrStorage
	}
	original, err := ResolveSource(source)
	if err != nil {
		return err
	}
	target, err := resolveFuture(filepath.Clean(dest))
	if err != nil {
		return ErrStorage
	}
	if !outside(original, target) || disjoint && !outside(target, original) {
		return ErrStorage
	}
	return nil
}

// Compare physical ancestors too: different case spellings can designate
// the same directory. Missing suffixes of a future cache are allowed.
func outside(base, candidate string) bool {
	root, err := os.Stat(base)
	if errors.Is(err, os.ErrNotExist) {
		return true
	}
	if err != nil {
		return false
	}
	for {
		info, err := os.Stat(candidate)
		if err == nil && os.SameFile(root, info) || err != nil && !errors.Is(err, os.ErrNotExist) {
			return false
		}
		parent := filepath.Dir(candidate)
		if parent == candidate {
			return true
		}
		candidate = parent
	}
}
