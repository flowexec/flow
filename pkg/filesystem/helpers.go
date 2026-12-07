package filesystem

import (
	"os"
	"path/filepath"
	"strings"

	cp "github.com/otiai10/copy"
)

const dataDirName = "flow"

// dirFromEnv reads a directory override from key, expanding a leading ~ since a quoted
// value reaches flow without shell expansion.
func dirFromEnv(key string) string {
	dir := os.Getenv(key)
	if dir != "~" && !strings.HasPrefix(dir, "~/") {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return dir
	}
	return filepath.Join(home, strings.TrimPrefix(dir, "~"))
}

func CopyFile(src, dst string) error {
	opts := cp.Options{
		PreserveTimes: true,
		PreserveOwner: true,
		OnError: func(src, dest string, err error) error {
			switch {
			case err == nil:
				return nil
			case strings.Contains(err.Error(), src):
				return err
			case os.IsExist(err):
				return nil
			case os.IsNotExist(err):
				if _, err := os.Create(dest); err != nil {
					return err
				}
				return nil
			}
			return err
		},
	}
	return cp.Copy(src, dst, opts)
}
