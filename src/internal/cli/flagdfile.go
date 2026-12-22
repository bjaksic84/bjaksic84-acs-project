package cli

import "path/filepath"

// flagdPath resolves the flagd file's path on disk (spec 7.7): a relative
// --file or flagd_file is under the module (dir), an absolute one is used as
// it is. Messages still name the file as given.
func flagdPath(dir, file string) string {
	if filepath.IsAbs(file) {
		return file
	}
	return filepath.Join(dir, file)
}
