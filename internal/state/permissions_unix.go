//go:build !windows

package state

import "os"

func SecureDirectory(path string) error { return os.Chmod(path, 0o700) }
