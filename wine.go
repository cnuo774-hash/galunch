package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0
}

func findWine(custom string) string {
	if custom != "" {
		if isExecutable(custom) {
			return custom
		}
		return ""
	}
	for _, name := range []string{"wine", "wine64"} {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}

	dirs := []string{"/opt/homebrew/bin", "/usr/local/bin", "/opt/local/bin"}
	appDirs := []string{"/Applications"}
	if home, err := os.UserHomeDir(); err == nil {
		appDirs = append(appDirs, filepath.Join(home, "Applications"))
	}
	for _, dir := range appDirs {
		for _, name := range []string{"Wine Stable.app", "Wine Devel.app", "Wine Staging.app"} {
			dirs = append(dirs, filepath.Join(dir, name, "Contents/Resources/wine/bin"))
		}
	}
	for _, dir := range dirs {
		for _, name := range []string{"wine", "wine64"} {
			if path := filepath.Join(dir, name); isExecutable(path) {
				return path
			}
		}
	}
	return ""
}

// gameOutput keeps the last few lines available for reporting a failed launch.
type gameOutput struct{ tail []byte }

func (w *gameOutput) Write(p []byte) (int, error) {
	const limit = 4096
	if len(p) >= limit {
		w.tail = append(w.tail[:0], p[len(p)-limit:]...)
		return len(p), nil
	}
	if extra := len(w.tail) + len(p) - limit; extra > 0 {
		copy(w.tail, w.tail[extra:])
		w.tail = w.tail[:len(w.tail)-extra]
	}
	w.tail = append(w.tail, p...)
	return len(p), nil
}

func (w *gameOutput) lastLine() string {
	lines := strings.Split(strings.TrimSpace(string(w.tail)), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}
