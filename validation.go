package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

func validateRequired(field, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("--%s is required", field)
	}
	return nil
}

func validateProfileName(name string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("profile name cannot be empty")
	}
	if strings.Contains(name, string(os.PathSeparator)) || strings.Contains(name, "/") || strings.Contains(name, "\\") {
		return errors.New("profile name must be a file name, not a path")
	}
	if name == "." || name == ".." || strings.Contains(name, "..") {
		return errors.New("profile name cannot contain '..'")
	}
	return nil
}
