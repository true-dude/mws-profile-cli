package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const yamlExt = ".yaml"

func profilePath(name string) string {
	return name + yamlExt
}

func findProfilePath(name string) (string, error) {
	candidates := []string{name + ".yaml", name + ".yml"}
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("profile %q not found", name)
}

func writeProfile(path string, profile Profile) error {
	content := fmt.Sprintf("user: %s\nproject: %s\n", yamlString(profile.User), yamlString(profile.Project))
	return os.WriteFile(filepath.Clean(path), []byte(content), 0o644)
}

func readProfile(path string) (Profile, error) {
	file, err := os.Open(filepath.Clean(path))
	if err != nil {
		return Profile{}, err
	}
	defer file.Close()

	values := make(map[string]string)
	scanner := bufio.NewScanner(file)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, ":")
		if !ok {
			return Profile{}, fmt.Errorf("invalid YAML at line %d", lineNumber)
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)

		parsed, err := parseYAMLString(value)
		if err != nil {
			return Profile{}, fmt.Errorf("invalid value for %q at line %d: %w", key, lineNumber, err)
		}
		values[key] = parsed
	}
	if err := scanner.Err(); err != nil {
		return Profile{}, err
	}

	profile := Profile{
		User:    values["user"],
		Project: values["project"],
	}
	if profile.User == "" {
		return Profile{}, errors.New("profile file does not contain user")
	}
	if profile.Project == "" {
		return Profile{}, errors.New("profile file does not contain project")
	}

	return profile, nil
}

func yamlString(value string) string {
	return strconv.Quote(value)
}

func parseYAMLString(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	if strings.HasPrefix(value, "\"") {
		return strconv.Unquote(value)
	}
	return value, nil
}
