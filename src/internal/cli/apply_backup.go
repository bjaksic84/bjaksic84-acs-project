package cli

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/gitx"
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
// and deletes every created file and directory (spec 6.6). A file that is as
// it was, since the write to it failed, isn't written, and a created path
// already removed with its parent directory is skipped. A path it can't put
// back doesn't stop it: it restores everything else and returns every
// failure.
func (b *backup) restore() error {
	var errs []error
	for path, data := range b.originals {
		if now, err := os.ReadFile(path); err == nil && bytes.Equal(now, data) {
			continue
		}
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

// commitState remembers what step 8 did in git (spec 6.5): the branch it
// started on, the branch it resolved and maybe switched to, and the files
// it staged, so a rollback can undo it.
type commitState struct {
	start    string
	branch   string
	onBranch bool // step 8 switched to branch
	files    []string
}

// undo undoes step 8's git changes (spec 6.5): it unstages the files,
// returns to the branch step 8 started on and deletes the branch it
// created, if one was left. The files are already restored by the time
// rollback calls it, so switching back is safe.
func (cs *commitState) undo(dir string) error {
	var errs []error
	if len(cs.files) > 0 {
		errs = append(errs, gitx.Unstage(dir, cs.files))
	}
	if cs.branch != "" && cs.branch != cs.start {
		if cs.onBranch {
			errs = append(errs, gitx.SwitchBranch(dir, cs.start))
		}
		exists, err := gitx.HasBranch(dir, cs.branch)
		if err != nil {
			errs = append(errs, err)
		} else if exists {
			errs = append(errs, gitx.DeleteBranch(dir, cs.branch))
		}
	}
	return errors.Join(errs...)
}

// rollback undoes a failed apply (spec 6.6, and 6.5 steps 6 and 8),
// prints err and returns the exit code: code when every change was rolled
// back, and ExitFail, with the failures printed too, when some weren't,
// since exit 3 says every change was rolled back (spec 4). cs is nil when
// step 8 did not run (steps 5 to 7); then only the files are restored.
func rollback(dir string, b *backup, cs *commitState, code int, err error) int {
	var rerr, gerr error
	rerr = b.restore()
	if cs != nil {
		gerr = cs.undo(dir)
	}
	if failed := errors.Join(rerr, gerr); failed != nil {
		return failf(ExitFail, "%v\nrollback failed: %v", err, failed)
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
