package config

import (
	"os"
	"path/filepath"
)

// AmgoConfigDir returns the user-level config directory for amgo.
// Example: ~/.config/amgo (Linux/macOS), %AppData%/amgo (Windows).
func AmgoConfigDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "amgo"), nil
}

// AmgoInstallDir returns the installed shared-data directory for amgo
// when the executable lives under PREFIX/bin.
func AmgoInstallDir() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	prefix := filepath.Dir(filepath.Dir(exe))
	return filepath.Join(prefix, "share", "amgo"), nil
}
