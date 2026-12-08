package cli

import (
	"fmt"
	"os"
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
// already removed with its parent directory is skipped.
func (b *backup) restore() error {
	for path, data := range b.originals {
		if err := os.WriteFile(path, data, b.modes[path]); err != nil {
			return fmt.Errorf("restore %s: %w", path, err)
		}
	}
	for _, path := range b.created {
		if err := os.RemoveAll(path); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("delete created %s: %w", path, err)
		}
	}
	return nil
}
