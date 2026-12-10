package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// backup remembers, for every file apply changes, its original contents and
// mode, and every file apply creates (spec 6.5 step 1), so a rollback can put
// the tree back the way apply found it (spec 6.6).
type backup struct {
	originals map[string][]byte
	modes     map[string]os.FileMode
	created   []string
}

func newBackup() *backup {
	return &backup{originals: map[string][]byte{}, modes: map[string]os.FileMode{}}
}

// record remembers that apply will change the file at path: its original
// contents and mode are kept when the file exists, and the file is remembered
// as created when it does not.
func (b *backup) record(path string) error {
	if _, ok := b.originals[path]; ok {
		return nil
	}
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			b.created = append(b.created, path)
			return nil
		}
		return fmt.Errorf("stat %s: %w", path, err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	b.originals[path] = data
	b.modes[path] = info.Mode()
	return nil
}

// recordDir remembers that apply will create the directory at path
// (spec 6.5 step 1); a rollback removes it (spec 6.6).
func (b *backup) recordDir(path string) error {
	for _, p := range b.created {
		if p == path {
			return nil
		}
	}
	b.created = append(b.created, path)
	return nil
}

// restore puts every backed-up file back with its original contents and mode
// and deletes every created file and directory (spec 6.6). A created path
// already removed with its parent directory is skipped. A path it can't put
// back doesn't stop it: it restores everything else and returns every
// failure.
func (b *backup) restore() error {
	var errs []error
	for path, data := range b.originals {
		if err := os.WriteFile(path, data, b.modes[path]); err != nil {
			errs = append(errs, fmt.Errorf("restore %s: %w", path, err))
		}
	}
	for _, path := range b.created {
		if err := os.RemoveAll(path); err != nil && !os.IsNotExist(err) {
			errs = append(errs, fmt.Errorf("delete created %s: %w", path, err))
		}
	}
	return errors.Join(errs...)
}

// rollback undoes a failed apply (spec 6.6, and 6.5 step 6), prints err
// and returns the exit code: code when every change was rolled back, and
// ExitFail, with the restore's failure printed too, when some weren't,
// since exit 3 says every change was rolled back (spec 4).
func rollback(b *backup, code int, err error) int {
	if rerr := b.restore(); rerr != nil {
		return failf(ExitFail, "%v\nrollback failed: %v", err, rerr)
	}
	return failf(code, "%v", err)
}

// firstMissingDir returns the outermost directory between dir (excluded)
// and path (included) that doesn't exist yet, or "" when path exists.
// os.MkdirAll(path) creates it and everything under it, so it is the one
// directory a rollback removes (spec 6.6: every directory apply created).
func firstMissingDir(dir, path string) (string, error) {
	dir, path = filepath.Clean(dir), filepath.Clean(path)
	missing := ""
	for p := path; p != dir && len(p) > len(dir); p = filepath.Dir(p) {
		_, err := os.Stat(p)
		if err == nil {
			break
		}
		if !os.IsNotExist(err) {
			return "", fmt.Errorf("stat %s: %w", p, err)
		}
		missing = p
	}
	return missing, nil
}
