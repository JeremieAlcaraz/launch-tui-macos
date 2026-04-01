package launchd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func MovePlistToTrash(service Service) error {
	if strings.TrimSpace(service.PlistPath) == "" {
		return fmt.Errorf("missing plist path")
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	trash := filepath.Join(home, ".Trash")
	if err := os.MkdirAll(trash, 0o755); err != nil {
		return err
	}

	base := filepath.Base(service.PlistPath)
	dest := filepath.Join(trash, base)
	if _, err := os.Stat(dest); err == nil {
		ts := time.Now().Format("20060102-150405")
		dest = filepath.Join(trash, fmt.Sprintf("%s.%s", base, ts))
	}

	return os.Rename(service.PlistPath, dest)
}
