package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var lidStateEnvKey = "HYPRMON_LID_STATE_PATHS"

func lidStatePaths() ([]string, error) {
	if env := os.Getenv(lidStateEnvKey); env != "" {
		paths := strings.Split(env, ":")
		return paths, nil
	}

	matches, err := filepath.Glob("/proc/acpi/button/lid/*/state")
	if err != nil {
		return nil, fmt.Errorf("glob lid state: %w", err)
	}
	return matches, nil
}

func isLidClosed() (bool, error) {
	paths, err := lidStatePaths()
	if err != nil {
		return false, err
	}
	if len(paths) == 0 {
		return false, nil
	}

	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return false, fmt.Errorf("read lid state: %w", err)
		}
		if strings.Contains(strings.ToLower(string(data)), "closed") {
			return true, nil
		}
	}
	return false, nil
}
