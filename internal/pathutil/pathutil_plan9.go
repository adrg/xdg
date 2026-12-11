package pathutil

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// UserHomeDir returns the home directory of the current user.
func UserHomeDir() string {
	if home := os.Getenv("home"); home != "" {
		return home
	}

	return "/"
}

// Exists returns true if the specified path exists.
func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil || errors.Is(err, fs.ErrExist)
}

// ExpandHome substitutes `~` and `$home` at the start of the specified `path`.
func ExpandHome(path string) string {
	home := UserHomeDir()
	if path == "" || home == "" {
		return path
	}
	// Only `~` on its own or followed by a separator refers to the current
	// user's home directory. `~user` refers to another user's home directory,
	// which is not substituted here, and `$homebrew` is a different variable
	// than `$home`.
	if path[0] == '~' && (len(path) == 1 || path[1] == '/') {
		return filepath.Join(home, path[1:])
	}
	if strings.HasPrefix(path, "$home") &&
		(len(path) == len("$home") || path[len("$home")] == '/') {
		return filepath.Join(home, path[5:])
	}

	return path
}
