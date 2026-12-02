package overlay

import "os"

// MigrateFile copies oldPath to newPath when newPath does not exist yet and
// oldPath does. It never overwrites and never deletes the old file. It reports
// whether a copy was made. Used to carry settings over from the old folder
// name (%AppData%\Lumio\Perch) to %AppData%\Perch.
func MigrateFile(oldPath, newPath string) bool {
	if _, err := os.Stat(newPath); err == nil {
		return false
	}
	b, err := os.ReadFile(oldPath)
	if err != nil {
		return false
	}
	if err := os.MkdirAll(dirOf(newPath), 0o755); err != nil {
		return false
	}
	return os.WriteFile(newPath, b, 0o644) == nil
}

func dirOf(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' || p[i] == '\\' {
			return p[:i]
		}
	}
	return "."
}
